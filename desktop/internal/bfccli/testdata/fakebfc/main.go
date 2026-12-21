// Command fakebfc stands in for bfc in the tests of bfccli and the desktop
// service. It answers from files in the directory it runs in, never from a
// plans ref:
//
//   - "version --json" prints {"version": "<FAKEBFC_VERSION or v9.9.9>"}.
//   - any other command prints the file named by its arguments joined with
//     "_" plus ".json" (such as list_--json.json) to stdout; a file
//     <name>.err is printed to stderr with exit code 1 instead; without
//     either it fails like bfc with an unknown command.
//   - "args" prints its working directory and arguments, one per line.
//   - "sleep" waits 10 seconds.
//
// "firstmate …" also appends "start|<arguments>" and "end|<arguments>" to
// firstmate.trace, sleeps 150 ms while firstmate.delay exists, and hangs
// while firstmate.hang exists: on an interrupt it writes firstmate.interrupted
// and fails, as bfc firstmate does. With firstmate.echo, "firstmate -m <text>"
// prints a reply event whose text is "echo: <text>".
//
// When the file <command>.json exists (the first argument only, such as
// comment.json) it is the fallback for any arguments of that command.
// Every call is appended to calls.log in the directory, one line of
// arguments separated by "|".
package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"
)

func main() {
	args := os.Args[1:]
	switch {
	case len(args) >= 1 && args[0] == "version":
		v := os.Getenv("FAKEBFC_VERSION")
		if v == "" {
			v = "v9.9.9"
		}
		fmt.Printf("{\"version\": %q}\n", v)
		return
	case len(args) >= 1 && args[0] == "args":
		wd, _ := os.Getwd()
		fmt.Println(wd)
		for _, a := range args[1:] {
			fmt.Println(a)
		}
		return
	case len(args) >= 1 && args[0] == "sleep":
		time.Sleep(10 * time.Second)
		return
	}
	if f, err := os.OpenFile("calls.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintln(f, strings.Join(args, "|"))
		_ = f.Close()
	}
	// answer streams answer.stream to stderr, then hangs while
	// answer.hang exists, then answers like any command.
	if len(args) > 0 && args[0] == "answer" {
		if data, err := os.ReadFile("answer.stream"); err == nil {
			for _, l := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
				fmt.Fprintln(os.Stderr, l)
				time.Sleep(10 * time.Millisecond)
			}
		}
		for {
			if _, err := os.Stat("answer.hang"); err != nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	if len(args) > 0 && args[0] == "firstmate" {
		if echoed := firstmate(args); echoed {
			return
		}
	}
	name := strings.Join(args, "_")
	if data, err := os.ReadFile(name + ".err"); err == nil {
		os.Stderr.Write(data)
		os.Exit(1)
	}
	if data, err := os.ReadFile(name + ".json"); err == nil {
		os.Stdout.Write(data)
		return
	}
	if len(args) > 0 {
		if data, err := os.ReadFile(args[0] + ".err"); err == nil {
			os.Stderr.Write(data)
			os.Exit(1)
		}
		if data, err := os.ReadFile(args[0] + ".json"); err == nil {
			os.Stdout.Write(data)
			return
		}
	}
	fmt.Fprintf(os.Stderr, "Error: unknown command %q for \"bfc\"\n", strings.Join(args, " "))
	os.Exit(1)
}

// firstmate plays one bfc firstmate call; it reports whether it printed
// the echo reply.
func firstmate(args []string) bool {
	trace := func(what string) {
		if f, err := os.OpenFile("firstmate.trace", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintf(f, "%s|%s\n", what, strings.Join(args, "|"))
			_ = f.Close()
		}
	}
	exists := func(name string) bool { _, err := os.Stat(name); return err == nil }
	trace("start")
	if exists("firstmate.delay") {
		time.Sleep(150 * time.Millisecond)
	}
	if exists("firstmate.hang") {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt)
		for exists("firstmate.hang") {
			select {
			case <-sig:
				_ = os.WriteFile("firstmate.interrupted", nil, 0o644)
				fmt.Fprintln(os.Stderr, "Error: context canceled")
				trace("end")
				os.Exit(1)
			case <-time.After(20 * time.Millisecond):
			}
		}
	}
	trace("end")
	if exists("firstmate.echo") && len(args) == 4 && args[1] == "-m" {
		fmt.Printf("{\"kind\":\"text\",\"text\":\"working\"}\n{\"kind\":\"reply\",\"text\":%q}\n", "echo: "+args[2])
		return true
	}
	return false
}
