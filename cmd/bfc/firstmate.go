package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/shellgate"
	"github.com/spf13/cobra"
)

const firstmateMark = "firstmate"

// firstmateCommands are the bfc commands of ADR 0044, the Gates, which bfc
// takes only on the developer's words (ADR 0049), and those of ADR 0057, 0060
// and 0061. bfc crew allow is not among them: it spends the developer's money.
var firstmateCommands = append([]string{"prime", "show", "list", "inbox", "new", "edit", "ask", "comment", "grill", "run", "sync"}, append(slices.Clone(core.Gates), "crew steer", "crew stop", "crew spawn", "crew close", "crew resume")...)

// firstmateReads are the commands that only read (ADR 0051, 0055). The last
// four cut a long output before it stays in the conversation.
var firstmateReads = []string{
	"git status", "git log", "git diff", "git show",
	"gh pr view", "gh pr list", "gh pr checks", "gh pr diff", "gh run view", "gh run list",
	"bfc usage", "bfc crew status", "bfc crew log", "bfc crew show",
	"head", "tail", "grep", "wc",
}

// firstmatePrefixes are the commands of the First mate as prefixes, with those
// that the config adds.
func firstmatePrefixes(added []string) []string {
	var all []string
	for _, name := range firstmateCommands {
		all = append(all, "bfc "+name)
	}
	return append(append(all, firstmateReads...), added...)
}

// firstmateRefusal says why the First mate may not run line and what it may,
// so that one corrected call passes. It is "" for a line of its commands and
// of the prefixes that the config adds, matched word by word, also behind rtk
// (ADR 0059).
func firstmateRefusal(line shellgate.Line, added []string) string {
	var why string
	bad := slices.IndexFunc(line.Parts, func(p shellgate.Part) bool {
		return !slices.ContainsFunc(firstmatePrefixes(added), func(prefix string) bool {
			want := strings.Fields(prefix)
			starts := func(words []string) bool { return len(words) >= len(want) && slices.Equal(words[:len(want)], want) }
			return starts(p.Words) || starts(p.BehindRtk())
		})
	})
	switch {
	case len(line.Parts) == 0:
		why = "the line has no command"
	// The lines of a heredoc that is not read as text are parts too, so only
	// the first part is surely a command that the First mate wrote.
	case line.Dynamic && bad != 0:
		why = "it has a substitution, a variable, a group, a comment, a carriage return, or a heredoc whose text the gate cannot tell from commands"
	case bad >= 0:
		words := line.Parts[bad].Words
		if words[0] == "bfc" {
			words = words[:min(2, len(words))]
		}
		why = "`" + clip(strings.Join(words, " "), 80) + "` is not one of its commands"
	case line.Redirect:
		why = "it writes its output to a file"
	default:
		return ""
	}
	return firstmateCannot + why + ".\n" +
		"It runs only bfc with " + strings.Join(firstmateCommands, ", ") + " (ADR 0044, 0057, 0060), and to read " + strings.Join(append(slices.Clone(firstmateReads), added...), ", ") + " (ADR 0051), alone or joined with ;, &&, || or |.\n" +
		"It gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\n" +
		"bfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\n" +
		"It reads code with Read, Grep and Glob. To find something out with another command, it starts a crewmate for the question: bfc crew spawn (ADR 0060)."
}

// firstmateCannot starts every refusal of a line of the First mate.
const firstmateCannot = "The First mate cannot run this line: "

func newFirstmateCmd() *cobra.Command {
	var message string
	var asJSON bool
	cmd := &cobra.Command{Use: "firstmate", Short: "Talk to the First mate in this clone's kept session", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if !cmd.Flags().Changed("message") {
			data, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			message = string(data)
		}
		if strings.TrimSpace(message) == "" {
			return errors.New("give the First mate a message with -m or stdin")
		}
		return runFirstmate(cmd, message, false, asJSON)
	}}
	cmd.Flags().StringVarP(&message, "message", "m", "", "message to the First mate (otherwise read stdin)")
	cmd.PersistentFlags().BoolVar(&asJSON, "json", false, "print event lines and the final reply as JSON")
	cmd.AddCommand(&cobra.Command{Use: "wake", Short: "Run a turn only when the developer's plans need it", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return runFirstmate(cmd, "", true, asJSON) }}, &cobra.Command{Use: "log", Short: "Read this clone's local First mate conversation", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return printFirstmateLog(cmd, asJSON) }})
	return cmd
}

// dontAsk keeps a denied command from becoming a permission prompt outside
// this one-turn command; the preset grants only the commands of ADR 0044 and
// ADR 0051.
//
// A wake is no message of the developer, so it runs at low effort.
func firstmateTask(prompt, session, model, root string, wake bool) agent.Task {
	allowed := []string{"Read", "Grep", "Glob"}
	for _, prefix := range firstmatePrefixes(nil) {
		allowed = append(allowed, bashPrefix(prefix))
	}
	effort := ""
	if wake {
		effort = effortLow
	}
	return agent.Task{Prompt: prompt, Session: session, Model: model, Effort: effort, Dir: root, AllowedTools: allowed, PermissionMode: "dontAsk", Env: []string{runEnv + "=" + firstmateMark, claude.StartedEnv + "=" + firstmateMark}}
}

type firstmateEvent struct {
	Kind    string          `json:"kind"`
	Text    string          `json:"text,omitempty"`
	Tool    string          `json:"tool,omitempty"`
	ToolID  string          `json:"tool_id,omitempty"`
	Input   json.RawMessage `json:"input,omitempty"`
	Session string          `json:"session,omitempty"`
}

type firstmateTurn struct {
	At      time.Time        `json:"at"`
	Message string           `json:"message"`
	Reply   string           `json:"reply"`
	Events  []firstmateEvent `json:"events"`
	Error   string           `json:"error,omitempty"`
}

func firstmateDir(cmd *cobra.Command) (string, error) {
	s, err := openStore(cmd)
	if err != nil {
		return "", err
	}
	common, err := s.CommonDir(cmd.Context())
	if err != nil {
		return "", err
	}
	return filepath.Join(common, "beforecode/firstmate"), nil
}

func runFirstmate(cmd *cobra.Command, message string, wake, asJSON bool) error {
	s, err := openStore(cmd)
	if err != nil {
		return err
	}
	dir, err := firstmateDir(cmd)
	if err != nil {
		return err
	}
	lock, _, err := runDir(dir).acquire(os.Getpid(), staleAfter)
	if err != nil {
		return err
	}
	if lock == nil {
		return errors.New("a First mate turn is running in this clone")
	}
	defer lock.release()
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	lock.keepAlive(ctx, heartbeat, cancel)
	cmd.SetContext(ctx)
	var previous firstmateSnapshot
	if err := readFirstmateJSON(filepath.Join(dir, "snapshot.json"), &previous); err != nil {
		// A disposable snapshot may be lost or corrupted independently of
		// the session. Rebuild context instead of guessing a delta.
		previous = firstmateSnapshot{}
	}
	current, err := gatherFirstmateSnapshot(cmd, previous)
	if err != nil {
		return err
	}
	if previous.Plans == nil {
		if err := os.Remove(filepath.Join(dir, "session")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	changes, shouldWake := firstmateChanges(previous, current)
	if wake && !shouldWake {
		// Establish a baseline on first open, but never consume a change since
		// a real turn: a later message still needs the full delta.
		if !previous.taken() {
			if err := saveFirstmateJSON(filepath.Join(dir, "snapshot.json"), current); err != nil {
				return err
			}
		}
		if asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(struct {
				Woke bool `json:"woke"`
			}{false})
		}
		return nil
	}
	if wake {
		message = "Continue from the changes in my plans; answer only what needs my attention."
	}
	data, err := os.ReadFile(filepath.Join(dir, "session"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	session := strings.TrimSpace(string(data))
	// The Gates of this turn check the developer's words against this record;
	// a wake has none (ADR 0049).
	if wake {
		err = recordWake(ctx, s)
	} else {
		err = recordMessage(ctx, s, firstmateMark, message)
	}
	if err != nil {
		return err
	}
	command, model, err := claudeSettings(s)
	if err != nil {
		return err
	}
	a := claude.New(claude.Options{Command: command, Env: extraEnv(cmd)})
	fresh := func() (string, error) {
		var b bytes.Buffer
		if err := renderFirstmate(&b, gatherFirstmate(cmd)); err != nil {
			return "", err
		}
		if crew := current.ended + reportLines(current.reports); crew != "" {
			b.WriteString("\n## New from the crewmates\n\n" + crew)
		}
		return b.String() + "\n## Developer's message\n\n" + message, nil
	}
	prompt := changes + "\n\n## Developer's message\n\n" + message
	if session == "" {
		prompt, err = fresh()
		if err != nil {
			return err
		}
	}
	turn := firstmateTurn{At: time.Now().UTC(), Message: message, Events: []firstmateEvent{}}
	for attempt := 0; attempt < 2; attempt++ {
		task := firstmateTask(prompt, session, model, s.Root(), wake)
		events, startErr := sessionsOf(ctx, s).start(ctx, a, work{role: roleFirstmate}, task)
		acted, result := false, false
		var failure error
		var pending []firstmateEvent
		if startErr != nil {
			failure = startErr
		} else {
			for e := range events {
				event := firstmateEvent{Kind: string(e.Kind), Text: e.Text, Tool: e.Tool, ToolID: e.ToolID, Input: e.Input, Session: e.Session}
				turn.Events = append(turn.Events, event)
				if e.Session != "" {
					if err := os.WriteFile(filepath.Join(dir, "session"), []byte(e.Session+"\n"), 0o600); err != nil && failure == nil {
						failure = err
					}
				}
				switch e.Kind {
				case agent.Text, agent.ToolUse:
					acted = true
					if asJSON {
						if err := json.NewEncoder(cmd.OutOrStdout()).Encode(event); err != nil && failure == nil {
							failure = err
						}
					}
				case agent.Result:
					result = true
					turn.Reply = e.Text
				case agent.Error:
					if failure == nil {
						failure = errors.New(e.Text)
					}
					pending = append(pending, event)
				}
			}
		}
		if failure != nil && session != "" && !acted && ctx.Err() == nil && attempt == 0 {
			session = ""
			turn.Reply = ""
			prompt, err = fresh()
			if err != nil {
				return err
			}
			continue
		}
		if failure == nil && !result {
			failure = errors.New("first mate turn ended without a result")
		}
		if ctx.Err() != nil {
			failure = ctx.Err()
		}
		if !lock.owns() {
			failure = errors.New("another First mate turn took over the lock")
		}
		if failure != nil {
			turn.Error = failure.Error()
			if len(pending) == 0 {
				pending = append(pending, firstmateEvent{Kind: "error", Text: failure.Error()})
			}
			if asJSON {
				for _, e := range pending {
					if err := json.NewEncoder(cmd.OutOrStdout()).Encode(e); err != nil {
						return err
					}
				}
			}
		}
		if err := appendFirstmateTurn(dir, turn); err != nil {
			return err
		}
		if failure != nil {
			return failure
		}
		// The snapshot is captured before the agent starts. Writes made during
		// this turn must still appear in the next turn's delta and wake checks,
		// except an Approval it carried out itself: it needs no wake to learn
		// of that (ADR 0049).
		if err := addOwnApprovals(ctx, s, &current, message); err != nil {
			return err
		}
		if len(current.reports) > 0 {
			d, err := runDirOf(ctx, s)
			if err != nil {
				return err
			}
			warn(cmd.ErrOrStderr(), blockUnhelped(ctx, cmd, s, d, current.reports, previous.Crew, current.Crew))
		}
		if err := saveFirstmateJSON(filepath.Join(dir, "snapshot.json"), current); err != nil {
			return err
		}
		if asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(firstmateEvent{Kind: "reply", Text: turn.Reply})
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), turn.Reply)
		return err
	}
	return errors.New("first mate could not start a session")
}

func appendFirstmateTurn(dir string, turn firstmateTurn) error {
	f, err := os.OpenFile(filepath.Join(dir, "log.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	err = json.NewEncoder(f).Encode(turn)
	cerr := f.Close()
	if err != nil {
		return err
	}
	return cerr
}

func printFirstmateLog(cmd *cobra.Command, asJSON bool) (retErr error) {
	dir, err := firstmateDir(cmd)
	if err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(dir, "log.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		if asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode([]firstmateTurn{})
		}
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { retErr = errors.Join(retErr, f.Close()) }()
	turns := []firstmateTurn{}
	dec := json.NewDecoder(f)
	for {
		var turn firstmateTurn
		err := dec.Decode(&turn)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		turns = append(turns, turn)
	}
	if asJSON {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(turns)
	}
	for _, t := range turns {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "You: %s\nFirst mate: %s\n", t.Message, t.Reply); err != nil {
			return err
		}
	}
	return nil
}

func readFirstmateJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
func saveFirstmateJSON(path string, v any) (retErr error) {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer func() {
		if err := os.Remove(name); !errors.Is(err, os.ErrNotExist) {
			retErr = errors.Join(retErr, err)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return errors.Join(err, f.Close())
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
