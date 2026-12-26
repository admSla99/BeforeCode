package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// session is a Claude Code with --input-format stream-json, as 2.1.356 was
// seen to behave (testdata/README.md): messages that come while the command of
// a turn runs are read when it ends, those that come later get a turn of their
// own, and an interrupt ends the turn and, a moment after its result, its
// command. It ends when the input is closed and nothing is unread.
//
// $FAKECLAUDE_EXEC is the command of each turn, with the message that began
// the turn in $FAKECLAUDE_PROMPT. $FAKECLAUDE_HANG makes the first turn go on
// until it is interrupted, without the result of its fixture; with "deaf" the
// session does not listen to an interrupt either, and with "deaf-once" only the
// first session of T-1 does that. $FAKECLAUDE_LINGER is how
// long, such as 300ms, a turn takes from its command to its result.
// With --max-budget-usd a turn whose results cost more than that in all ends
// with the error of Claude Code, and messages after it are never read.
// $FAKECLAUDE_STDIN_LOG is a file every line of the input is appended to.
type session struct {
	prompt string
	queue  []message
	lines  chan message
	closed bool
	// id is the session_id: that of the fixture, else "words".
	id string
	// interrupted is set by an interrupt and cleared when a turn begins.
	interrupted bool
	// budget is what --max-budget-usd allows this process, 0 without it, and
	// cost what its results cost.
	budget, cost float64
	// ending is closed when the command of an interrupted turn has ended.
	ending chan struct{}
}

type message struct {
	Type    string `json:"type"`
	UUID    string `json:"uuid"`
	Message struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"message"`
	RequestID string `json:"request_id"`
	raw       []byte
}

func (m message) text() string {
	if len(m.Message.Content) == 0 {
		return ""
	}
	return m.Message.Content[0].Text
}

func newSession() *session {
	if os.Getenv("FAKECLAUDE_HANG") == "deaf-once" {
		hang := "deaf"
		if wd, _ := os.Getwd(); slices.Contains(os.Args, "--resume") || filepath.Base(wd) != "T-1" {
			hang = ""
		}
		_ = os.Setenv("FAKECLAUDE_HANG", hang)
	}
	s := &session{lines: make(chan message), id: "words"}
	if i := slices.Index(os.Args, "--max-budget-usd"); i >= 0 {
		s.budget, _ = strconv.ParseFloat(os.Args[i+1], 64)
	}
	if data, err := os.ReadFile(os.Getenv("FAKECLAUDE_FIXTURE")); err == nil {
		first, _, _ := strings.Cut(string(data), "\n")
		var l struct {
			ID string `json:"session_id"`
		}
		if json.Unmarshal([]byte(first), &l) == nil && l.ID != "" {
			s.id = l.ID
		}
	}
	go func() {
		defer close(s.lines)
		in := bufio.NewReader(os.Stdin)
		for {
			row, err := in.ReadBytes('\n')
			if len(bytes.TrimSpace(row)) > 0 {
				m := message{raw: row}
				if json.Unmarshal(row, &m) != nil {
					os.Exit(3)
				}
				if path := os.Getenv("FAKECLAUDE_STDIN_LOG"); path != "" {
					f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
					if err != nil {
						os.Exit(3)
					}
					_, _ = f.Write(row)
					_ = f.Close()
				}
				s.lines <- m
			}
			if err != nil {
				return
			}
		}
	}()
	if !s.next(nil) {
		os.Exit(0)
	}
	s.prompt = s.queue[0].text()
	return s
}

// next takes one line of the input, or returns true when done is closed. It
// returns false at the end of the input.
func (s *session) next(done <-chan struct{}) bool {
	lines := s.lines
	if s.closed {
		if done == nil {
			return false
		}
		lines = nil
	}
	select {
	case <-done:
	case <-time.After(time.Hour): // without a timer Go calls a hang a deadlock
	case m, ok := <-lines:
		switch {
		case !ok:
			s.closed = true
			return false
		case m.Type == "user":
			s.queue = append(s.queue, m)
		case m.Type == "control_request" && os.Getenv("FAKECLAUDE_HANG") != "deaf":
			fmt.Printf("{\"type\":\"control_response\",\"response\":{\"subtype\":\"success\",\"request_id\":%q}}\n", m.RequestID)
			s.interrupted = true
		}
	}
	return true
}

// wait takes the input until done is closed or the turn is interrupted.
func (s *session) wait(done <-chan struct{}) {
	for !s.interrupted {
		select {
		case <-done:
			return
		default:
		}
		s.next(done)
	}
}

// read prints every unread message again, which says that it was read.
func (s *session) read() {
	for _, m := range s.queue {
		var line map[string]any
		_ = json.Unmarshal(m.raw, &line)
		line["isReplay"], line["session_id"] = true, s.id
		data, _ := json.Marshal(line)
		fmt.Println(string(data))
	}
	s.queue = nil
}

func (s *session) run() {
	code, _ := strconv.Atoi(os.Getenv("FAKECLAUDE_EXIT"))
	interrupted := false
	for first := true; ; first = false {
		for len(s.queue) == 0 {
			if !s.next(nil) {
				if s.ending != nil {
					<-s.ending
				}
				os.Exit(code)
			}
		}
		s.interrupted = false
		if s.exhausted() {
			s.queue = nil // unread
			s.overBudget("{}")
			code = 1
			continue
		}
		prompt := s.queue[0].text()
		s.read()
		if interrupted {
			// The model thinks before it runs a command. bfc kills the process
			// within that time, and Windows would leave the command behind,
			// where it works beside the session that goes on.
			time.Sleep(3 * time.Second)
		}
		s.turn(prompt, first && os.Getenv("FAKECLAUDE_HANG") != "")
		if s.interrupted {
			interrupted = true
			fmt.Printf(`{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["[ede_diagnostic] stop_reason=tool_use"],"session_id":%q,"duration_ms":7,"modelUsage":{"m":{"outputTokens":7}},"model_usage_since_last_result":{"m":{"outputTokens":7}}}`+"\n", s.id)
			code = 1
		}
		if s.exhausted() {
			code = 1
		}
	}
}

func (s *session) exhausted() bool { return s.budget > 0 && s.cost > s.budget }

// overBudget prints the result of a turn that --max-budget-usd ended.
func (s *session) overBudget(usage string) {
	fmt.Printf(`{"type":"result","subtype":"error_max_budget_usd","is_error":true,"errors":["Reached maximum budget ($%g)"],"session_id":%q,"duration_ms":7,"model_usage_since_last_result":%s}`+"\n", s.budget, s.id, usage)
}

// spend adds up what a result line costs and prints it, or the error of a
// process that went over its budget with it.
func (s *session) spend(result string) {
	type usage map[string]struct {
		CostUSD float64 `json:"costUSD"`
	}
	var l struct {
		Turn json.RawMessage `json:"model_usage_since_last_result"`
		All  json.RawMessage `json:"modelUsage"`
	}
	_ = json.Unmarshal([]byte(result), &l)
	if l.Turn == nil {
		l.Turn = l.All
	}
	var models usage
	_ = json.Unmarshal(l.Turn, &models)
	for _, m := range models {
		s.cost += m.CostUSD
	}
	if s.exhausted() {
		s.overBudget(string(l.Turn))
		return
	}
	fmt.Print(result)
}

func (s *session) turn(prompt string, hang bool) {
	fixture := os.Getenv("FAKECLAUDE_FIXTURE")
	script := os.Getenv("FAKECLAUDE_EXEC")
	if wd, _ := os.Getwd(); script != "" && beneathGit(wd) {
		fmt.Fprintf(os.Stderr, "Claude requested permissions to edit %s which is a sensitive file.\n", filepath.Join(wd, "file"))
		script = ""
	}
	if script != "" {
		c := exec.Command("sh", "-c", script)
		c.Env = append(os.Environ(), "FAKECLAUDE_PROMPT="+prompt)
		c.Stderr = os.Stderr
		c.WaitDelay = time.Second
		var stdout strings.Builder
		c.Stdout = &stdout
		if err := c.Start(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		done := make(chan struct{})
		var err error
		go func() {
			err = c.Wait()
			close(done)
		}()
		s.wait(done)
		if s.interrupted {
			// Killed before this, Claude Code leaves the command running.
			s.ending = make(chan struct{})
			time.AfterFunc(300*time.Millisecond, func() {
				_ = c.Process.Kill()
				<-done
				close(s.ending)
			})
			return
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		for _, line := range strings.Split(stdout.String(), "\n") {
			if path, ok := strings.CutPrefix(strings.TrimSpace(line), "fixture="); ok {
				fixture = path
			}
		}
	}
	s.read()
	var results []string
	if fixture != "" {
		data, err := os.ReadFile(fixture)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		for _, line := range strings.SplitAfter(string(data), "\n") {
			var l message
			if json.Unmarshal([]byte(line), &l) == nil && l.Type == "result" {
				results = append(results, line)
				continue
			}
			fmt.Print(line)
		}
	}
	if hang {
		s.wait(make(chan struct{}))
		return
	}
	if d, err := time.ParseDuration(os.Getenv("FAKECLAUDE_LINGER")); err == nil {
		done := make(chan struct{})
		time.AfterFunc(d, func() { close(done) })
		s.wait(done)
		if s.interrupted {
			return
		}
	}
	fmt.Fprint(os.Stderr, os.Getenv("FAKECLAUDE_STDERR"))
	for _, r := range results {
		s.spend(r)
	}
	if len(results) == 0 {
		// Without a result the session failed: it ends by itself, also while
		// its input is open.
		code, _ := strconv.Atoi(os.Getenv("FAKECLAUDE_EXIT"))
		os.Exit(code)
	}
}
