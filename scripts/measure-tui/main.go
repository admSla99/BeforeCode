//go:build windows

// Command measure-tui times how long the TUI takes to show a plan, from Enter
// in the plan list until the text of the plan is on the screen. It runs the
// real bfc in a Windows pseudo console, a new process for each run, so that
// every run is a first open. desktop/scripts/measure-open.mjs starts it, in a
// clone of its own; it prints the times as JSON, in milliseconds.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/charmbracelet/x/vt"
	"golang.org/x/sys/windows"
)

const (
	columns = 160
	rows    = 45
	limit   = 60 * time.Second
)

func main() {
	bfc := flag.String("bfc", "", "the bfc to run")
	dir := flag.String("dir", "", "the clone to run it in")
	plan := flag.String("plan", "", "the Short ID of the plan to open")
	marker := flag.String("marker", "", "text of the plan that the screen shows once it is open")
	runs := flag.Int("runs", 5, "how many times to open the plan")
	settle := flag.Duration("settle", 5*time.Second, "how long the plan list rests before Enter")
	flag.Parse()

	var times []float64
	for range *runs {
		d, err := open(*bfc, *dir, *plan, *marker, *settle)
		if err != nil {
			fmt.Fprintln(os.Stderr, "measure-tui:", err)
			os.Exit(1)
		}
		times = append(times, float64(d.Microseconds())/1000)
	}
	if err := json.NewEncoder(os.Stdout).Encode(times); err != nil {
		fmt.Fprintln(os.Stderr, "measure-tui:", err)
		os.Exit(1)
	}
}

// open starts the TUI, goes to the plan in the plan list and times Enter.
func open(bfc, dir, plan, marker string, settle time.Duration) (time.Duration, error) {
	t, err := start(bfc, dir)
	if err != nil {
		return 0, err
	}
	defer t.close()

	const list = "BeforeCode · plans"
	if _, err := t.wait("the Inbox", func(s string) bool { return strings.Contains(s, "BeforeCode") }); err != nil {
		return 0, err
	}
	time.Sleep(time.Second)
	t.send("\t")
	if _, err := t.wait("the plan list", func(s string) bool { return strings.Contains(s, list) }); err != nil {
		return 0, err
	}
	// The s key cycles the state filter; a done plan is listed under all.
	for i := 0; !strings.Contains(t.screen(), "state: all"); i++ {
		if i == 10 {
			return 0, errors.New("no state filter all:\n" + t.screen())
		}
		t.send("s")
		time.Sleep(300 * time.Millisecond)
	}
	t.send("/")
	time.Sleep(300 * time.Millisecond)
	for _, r := range plan {
		t.send(string(r))
		time.Sleep(30 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
	t.send("\r") // ends the search
	time.Sleep(settle)
	if s := t.screen(); !strings.Contains(s, plan) || strings.Contains(s, marker) {
		return 0, fmt.Errorf("the list does not show %s alone, or shows %q already:\n%s", plan, marker, s)
	}

	from := time.Now()
	t.send("\r")
	shown, err := t.wait("the text of "+plan, func(s string) bool {
		return strings.Contains(s, marker) && !strings.Contains(s, list) && !strings.Contains(s, "Loading ")
	})
	if err != nil {
		return 0, err
	}
	return shown.Sub(from), nil
}

// terminal is a bfc in a pseudo console and the screen it draws.
type terminal struct {
	console windows.Handle
	process windows.Handle
	in      *os.File // what is typed
	out     *os.File // what bfc draws

	mu      sync.Mutex
	emu     *vt.Emulator
	changed chan struct{}
}

func start(bfc, dir string) (*terminal, error) {
	var inRead, inWrite, outRead, outWrite windows.Handle
	if err := windows.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		return nil, err
	}
	if err := windows.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		return nil, err
	}
	t := &terminal{
		in:  os.NewFile(uintptr(inWrite), "in"),
		out: os.NewFile(uintptr(outRead), "out"),
		emu: vt.NewEmulator(columns, rows), changed: make(chan struct{}, 1),
	}
	if err := windows.CreatePseudoConsole(windows.Coord{X: columns, Y: rows}, inRead, outWrite, 0, &t.console); err != nil {
		return nil, fmt.Errorf("pseudo console: %w", err)
	}
	// The pseudo console holds its own copies of these ends.
	_ = windows.CloseHandle(inRead)
	_ = windows.CloseHandle(outWrite)

	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return nil, err
	}
	defer attrs.Delete()
	// The attribute's value is the handle itself, not a pointer to it.
	if err := attrs.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, *(*unsafe.Pointer)(unsafe.Pointer(&t.console)), unsafe.Sizeof(t.console)); err != nil {
		return nil, err
	}
	si := windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
	si.Cb = uint32(unsafe.Sizeof(si))
	// Without this, bfc would take the handles of a redirected parent instead
	// of the pseudo console.
	si.Flags = windows.STARTF_USESTDHANDLES
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{bfc, "tui"}))
	if err != nil {
		return nil, err
	}
	cwd, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return nil, err
	}
	var pi windows.ProcessInformation
	if err := windows.CreateProcess(nil, line, nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT, nil, cwd, &si.StartupInfo, &pi); err != nil {
		return nil, fmt.Errorf("start %s: %w", bfc, err)
	}
	_ = windows.CloseHandle(pi.Thread)
	t.process = pi.Process

	// The emulator answers what the program asks the terminal.
	go func() { _, _ = io.Copy(t.in, t.emu) }()
	go t.read()
	return t, nil
}

func (t *terminal) read() {
	buf := make([]byte, 32*1024)
	for {
		n, err := t.out.Read(buf)
		if n > 0 {
			t.mu.Lock()
			_, _ = t.emu.Write(buf[:n])
			t.mu.Unlock()
			select {
			case t.changed <- struct{}{}:
			default:
			}
		}
		if err != nil {
			return
		}
	}
}

func (t *terminal) screen() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.emu.String()
}

func (t *terminal) send(keys string) { _, _ = t.in.WriteString(keys) }

// wait returns when the screen first satisfied ok.
func (t *terminal) wait(what string, ok func(string) bool) (time.Time, error) {
	deadline := time.After(limit)
	for {
		if ok(t.screen()) {
			return time.Now(), nil
		}
		select {
		case <-t.changed:
		case <-deadline:
			return time.Time{}, fmt.Errorf("%s did not show within %s:\n%s", what, limit, t.screen())
		}
	}
}

func (t *terminal) close() {
	t.send("q")
	if ev, _ := windows.WaitForSingleObject(t.process, 5000); ev != windows.WAIT_OBJECT_0 {
		_ = windows.TerminateProcess(t.process, 1)
		_, _ = windows.WaitForSingleObject(t.process, 5000)
	}
	windows.ClosePseudoConsole(t.console)
	_ = windows.CloseHandle(t.process)
	_ = t.in.Close()
	_ = t.out.Close()
}
