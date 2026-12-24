// Command fakeclaude stands in for Claude Code in the tests of the claude
// package. It writes its arguments and working directory to
// $FAKECLAUDE_ARGS, prints the stream-json fixture $FAKECLAUDE_FIXTURE line
// by line, writes $FAKECLAUDE_STDERR to stderr, then sleeps forever when
// $FAKECLAUDE_HANG is set, or exits with $FAKECLAUDE_EXIT. When it is
// started with --resume and $FAKECLAUDE_RESUME_FIXTURE is set, it uses the
// $FAKECLAUDE_RESUME_* variables instead, so that a resumed turn can fail
// while a new one succeeds. $FAKECLAUDE_EXEC, when set, is a shell command
// it runs first, standing in for a tool the agent runs; like Claude Code,
// which refuses writes beneath a .git directory, it does not run it in a
// working directory there. $FAKECLAUDE_ARGS_LOG,
// when set, is a file every start appends its arguments to, as one block
// that starts with "start", so that a test can read all of a run's sessions.
// The command gets the prompt in $FAKECLAUDE_PROMPT, so that it can play the
// role the prompt asks for, and a line "fixture=<path>" on its standard
// output makes the turn print that fixture instead of $FAKECLAUDE_FIXTURE.
//
// With --input-format stream-json it takes the prompt and words from standard
// input as Claude Code does (see words.go).
package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	var in *session
	if i := slices.Index(os.Args, "--input-format"); i >= 0 && os.Args[i+1] == "stream-json" {
		in = newSession()
		// The rest of the fake, and what it records, has the prompt as the
		// last argument.
		os.Args = append(os.Args, "--", in.prompt)
	}
	// $FAKECLAUDE_REFUSE_MODEL names a model that --model is refused with:
	// an error result and exit 1, as Claude Code does for a model it does not
	// know (an unrecorded stand-in; the wording is Claude Code's).
	if refused := os.Getenv("FAKECLAUDE_REFUSE_MODEL"); refused != "" {
		if i := slices.Index(os.Args, "--model"); i >= 0 && i+1 < len(os.Args) && os.Args[i+1] == refused {
			msg := "There's an issue with the selected model (" + refused + "). It may not exist or you may not have access to it."
			fmt.Printf("{\"type\":\"result\",\"is_error\":true,\"result\":%q,\"session_id\":\"\"}\n", msg)
			fmt.Fprintln(os.Stderr, msg)
			os.Exit(1)
		}
	}
	if slices.Contains(os.Args[1:], "--resume") && os.Getenv("FAKECLAUDE_RESUME_FIXTURE") != "" {
		for _, v := range []string{"FIXTURE", "STDERR", "EXIT"} {
			_ = os.Setenv("FAKECLAUDE_"+v, os.Getenv("FAKECLAUDE_RESUME_"+v))
		}
	}
	if path := os.Getenv("FAKECLAUDE_ARGS"); path != "" {
		wd, _ := os.Getwd()
		record := "dir=" + wd + "\n" + strings.Join(os.Args[1:], "\n") + "\n"
		if err := os.WriteFile(path, []byte(record), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	if path := os.Getenv("FAKECLAUDE_ARGS_LOG"); path != "" {
		wd, _ := os.Getwd()
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Fprintf(f, "start\ndir=%s\n%s\n", wd, strings.Join(os.Args[1:], "\n"))
		_ = f.Close()
	}
	// Runner concurrency tests synchronize real child sessions without timing sleeps.
	if url := os.Getenv("FAKECLAUDE_WAIT_URL"); url != "" {
		wd, _ := os.Getwd()
		if strings.Contains(filepath.ToSlash(wd), "/worktrees/") && !strings.HasPrefix(os.Args[len(os.Args)-1], "You review the change") {
			client := http.Client{Timeout: 15 * time.Second}
			res, err := client.Get(url + "/" + filepath.Base(wd))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			_ = res.Body.Close()
		}
	}
	if in != nil {
		in.run()
	}
	script := os.Getenv("FAKECLAUDE_EXEC")
	if wd, _ := os.Getwd(); script != "" && beneathGit(wd) {
		// Claude Code treats every path beneath a .git directory as
		// protected and refuses its writes in -p sessions, from its file
		// tools and from shell redirects alike; the wording is Claude Code's.
		fmt.Fprintf(os.Stderr, "Claude requested permissions to edit %s which is a sensitive file.\n", filepath.Join(wd, "file"))
		script = ""
	}
	if script != "" {
		c := exec.Command("sh", "-c", script)
		c.Env = append(os.Environ(), "FAKECLAUDE_PROMPT="+os.Args[len(os.Args)-1])
		c.Stderr = os.Stderr
		var stdout strings.Builder
		c.Stdout = &stdout
		if err := c.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		for _, line := range strings.Split(stdout.String(), "\n") {
			if path, ok := strings.CutPrefix(strings.TrimSpace(line), "fixture="); ok {
				_ = os.Setenv("FAKECLAUDE_FIXTURE", path)
			}
		}
	}
	if path := os.Getenv("FAKECLAUDE_FIXTURE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		os.Stdout.Write(data)
	}
	fmt.Fprint(os.Stderr, os.Getenv("FAKECLAUDE_STDERR"))
	if h := os.Getenv("FAKECLAUDE_HANG"); h != "" && h != "deaf-once" {
		time.Sleep(time.Hour)
	}
	code, _ := strconv.Atoi(os.Getenv("FAKECLAUDE_EXIT"))
	os.Exit(code)
}

// beneathGit reports whether dir lies beneath a directory named .git.
func beneathGit(dir string) bool {
	for _, part := range strings.Split(filepath.ToSlash(dir), "/") {
		if strings.EqualFold(part, ".git") {
			return true
		}
	}
	return false
}
