package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file lets an agent carry out a Gate that the developer asked for in
// words (ADR 0049): the record of the developer's messages of each session,
// and the check of the words an agent quotes against it. Code checks facts
// only: who wrote the words, where, and that the plan has not changed since.
// What the words mean is the agent's to judge.

// sessionEnv is the variable in which Claude Code gives a command the ID of
// the session that runs it. The UserPromptSubmit hook gets the same ID.
const sessionEnv = "CLAUDE_CODE_SESSION_ID"

const (
	// wordsDirName is where the record lives, in the clone's common git
	// directory: one file for each session.
	wordsDirName = "beforecode/words"
	// maxWordsEntries is how many entries a session keeps, the newest.
	maxWordsEntries = 20
	// wordsAge is how long a session's file is kept after its last entry.
	wordsAge = 7 * 24 * time.Hour
)

// wordsEntry is one line of a session's record: a message of the developer,
// a wake of the First mate, or a confirmation bfc told the agent to ask for.
type wordsEntry struct {
	At   time.Time `json:"at"`
	Text string    `json:"text,omitempty"`
	// Tip is the tip of the Plans ref when the message was sent.
	Tip  string `json:"tip,omitempty"`
	Wake bool   `json:"wake,omitempty"`
	// Ask is "<command> <plan ULID>" of a Gate that waits for a confirmation.
	Ask string `json:"ask,omitempty"`
}

var sessionName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

// wordsRecord is the record of one session.
type wordsRecord struct{ path string }

func openWords(ctx context.Context, s *store.Store, session string) (wordsRecord, error) {
	if !sessionName.MatchString(session) {
		return wordsRecord{}, fmt.Errorf("%q is not a session ID", session)
	}
	common, err := s.CommonDir(ctx)
	if err != nil {
		return wordsRecord{}, err
	}
	return wordsRecord{filepath.Join(common, filepath.FromSlash(wordsDirName), session+".jsonl")}, nil
}

// read returns the entries, oldest first. A line it cannot read is left out.
func (r wordsRecord) read() ([]wordsEntry, error) {
	data, err := os.ReadFile(r.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []wordsEntry
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(nil, len(data)+1)
	for sc.Scan() {
		var e wordsEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			out = append(out, e)
		}
	}
	return out, sc.Err()
}

// add appends e, keeps the newest entries and removes the files of sessions
// that are over.
func (r wordsRecord) add(e wordsEntry) (retErr error) {
	entries, err := r.read()
	if err != nil {
		return err
	}
	entries = append(entries, e)
	entries = entries[max(0, len(entries)-maxWordsEntries):]
	dir := filepath.Dir(r.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, e := range entries {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	f, err := os.CreateTemp(dir, ".words-*")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.Remove(f.Name()); !errors.Is(err, fs.ErrNotExist) {
			retErr = errors.Join(retErr, err)
		}
	}()
	_, err = f.Write(b.Bytes())
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), r.path); err != nil {
		return err
	}
	pruneWords(dir, e.At)
	return nil
}

// pruneWords removes the files whose last entry is older than wordsAge.
func pruneWords(dir string, now time.Time) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, f := range files {
		if info, err := f.Info(); err == nil && now.Sub(info.ModTime()) > wordsAge {
			_ = os.Remove(filepath.Join(dir, f.Name()))
		}
	}
}

// recordMessage records a message the developer sent to session.
func recordMessage(ctx context.Context, s *store.Store, session, text string) error {
	tip, err := s.Tip(ctx)
	if errors.Is(err, store.ErrNotInitialised) {
		return nil // no plan a Gate could be for
	}
	if err != nil {
		return err
	}
	r, err := openWords(ctx, s, session)
	if err != nil {
		return err
	}
	return r.add(wordsEntry{At: time.Now().UTC(), Text: text, Tip: tip})
}

// recordWake records that the next turn of the First mate answers no message.
func recordWake(ctx context.Context, s *store.Store) error {
	r, err := openWords(ctx, s, firstmateMark)
	if err != nil {
		return err
	}
	return r.add(wordsEntry{At: time.Now().UTC(), Wake: true})
}

func newHookPromptCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "prompt",
		Short: "Claude Code UserPromptSubmit hook: remember what the developer said, for Gates in their words",
		Long: `Claude Code UserPromptSubmit hook (ADR 0049). It keeps the developer's
messages of each session in .git/beforecode/words/, so that bfc can check the
words an agent quotes with --words when it carries out a Gate. The record is
local: the last 20 messages of a session, and no session older than 7 days.

It prints nothing and never fails, so it cannot hold up a prompt. It records
nothing in the sessions that bfc starts.`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			if by, unattended := sessionKind(cmd); by != "" || unattended {
				return
			}
			var in struct {
				Session string `json:"session_id"`
				Cwd     string `json:"cwd"`
				Prompt  string `json:"prompt"`
			}
			if json.NewDecoder(cmd.InOrStdin()).Decode(&in) != nil || strings.TrimSpace(in.Prompt) == "" {
				return
			}
			if in.Cwd == "" {
				in.Cwd, _ = workDir(cmd)
			}
			if s, err := openStoreAt(cmd, in.Cwd); err == nil {
				// A message that is not recorded makes a later Gate refuse
				// and say so.
				_ = recordMessage(cmd.Context(), s, in.Session, in.Prompt)
			}
		},
	}
}

// sentences splits text at the ends of its sentences and at line breaks. A
// mark ends a sentence only before a blank, so that v0.9 stays whole. White
// space, the marks at the end and quotation marks around a sentence do not
// count.
func sentences(text string) []string {
	var out []string
	add := func(s string) {
		s = strings.Join(strings.Fields(s), " ")
		s = strings.TrimFunc(s, func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune(".!?…。！？\"'“”„‚‘’«»`*>", r)
		})
		if s != "" {
			out = append(out, s)
		}
	}
	rs := []rune(text)
	start := 0
	for i, r := range rs {
		ends := r == '\n' || strings.ContainsRune("。！？", r) ||
			strings.ContainsRune(".!?…", r) && blankAfter(rs[i+1:])
		if ends {
			add(string(rs[start:i]))
			start = i + 1
		}
	}
	add(string(rs[start:]))
	return out
}

// blankAfter reports whether rest starts with a blank, after closing
// quotation marks and brackets, or is empty.
func blankAfter(rest []rune) bool {
	for _, r := range rest {
		if !strings.ContainsRune("\"'”’“‘»)`*", r) {
			return unicode.IsSpace(r)
		}
	}
	return true
}

// quotes reports whether words are one or more whole sentences of message,
// one after the other.
func quotes(message, words string) bool {
	all, want := sentences(message), sentences(words)
	if len(want) == 0 {
		return false
	}
	for i := 0; i+len(want) <= len(all); i++ {
		if slices.Equal(all[i:i+len(want)], want) {
			return true
		}
	}
	return false
}

// sessionKind tells a session a developer talks to from the others. by is
// firstmateMark in a turn of the First mate and "" in a session that bfc did
// not start; unattended is set in every other session bfc started. Both
// marks count, because a session started inside the First mate's, such as a
// Grill, inherits BFC_RUN.
func sessionKind(cmd *cobra.Command) (by string, unattended bool) {
	mark, _ := lookupEnv(cmd, runEnv)
	started, _ := lookupEnv(cmd, claude.StartedEnv)
	switch {
	case mark == "" && started == "":
		return "", false
	case mark == firstmateMark && started == firstmateMark:
		return firstmateMark, false
	}
	return "", true
}

// spoken is what a Gate that an agent carries out writes into its Event.
type spoken struct{ agent, words string }

type spokenKey struct{}

// spokenOf returns the words that guardGates accepted for the command of
// ctx; empty for a Gate that a person takes.
func spokenOf(ctx context.Context) spoken {
	sp, _ := ctx.Value(spokenKey{}).(spoken)
	return sp
}

// confirmed are the Gates that are final, so the agent asks once more.
var confirmed = []string{"close", "done"}

// gateEvents are the Events of the Gates, by command.
var gateEvents = map[string]core.EventType{
	"submit": core.Submitted, "approve": core.Approved, "request-changes": core.ChangesRequested,
	"withdraw": core.Withdrawn, "close": core.Closed, "done": core.Done,
}

// addWordsFlags gives a Gate the flags an agent needs.
func addWordsFlags(c *cobra.Command) {
	c.Flags().String("words", "", "for an agent: the developer's own sentence that asks for this, word for word (ADR 0049)")
	if slices.Contains(confirmed, c.Name()) {
		c.Flags().String("confirm", "", "for an agent: the developer's answer to the question bfc told it to ask, word for word")
	}
}

// checkWords decides whether the Gate cmd may run, and puts the words into
// its context when an agent carries it out. args are the arguments of the
// Gate, the plan first.
func checkWords(cmd *cobra.Command, args []string) error {
	words, _ := cmd.Flags().GetString("words")
	confirm := ""
	if cmd.Flags().Lookup("confirm") != nil {
		confirm, _ = cmd.Flags().GetString("confirm")
	}
	harness := insideAgent(cmd)
	if harness == "" {
		if words != "" || confirm != "" {
			return errors.New("--words is for an agent that carries out what the developer asked for; leave it out")
		}
		return nil
	}
	form := fmt.Sprintf("bfc %s %s --words \"<the developer's sentence, word for word>\"", cmd.Name(), args[0])
	if strings.TrimSpace(words) == "" {
		return fmt.Errorf("%w. When the developer asked you for it in this session, quote them: %s. Otherwise ask them", core.ErrGateForPeople, form)
	}
	for _, name := range []string{"message", "skip-check"} {
		if f := cmd.Flags().Lookup(name); f != nil && f.Changed {
			return fmt.Errorf("--%s is for a person; an agent gives only the developer's words: %s", name, form)
		}
	}

	session, unattended := sessionKind(cmd)
	if unattended {
		return fmt.Errorf("%w; this session works unattended, so nobody can have asked for it here", core.ErrGateForPeople)
	}
	if session == "" {
		session, _ = lookupEnv(cmd, sessionEnv)
	}
	ctx := cmd.Context()
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return err
	}
	r, err := openWords(ctx, s, session)
	if err != nil {
		return fmt.Errorf("bfc cannot tell which session this is, so it cannot check the words (%w); ask the developer to run it", err)
	}
	entries, err := r.read()
	if err != nil {
		return err
	}
	said := slices.DeleteFunc(slices.Clone(entries), func(e wordsEntry) bool { return e.Ask != "" })
	switch {
	case len(said) == 0:
		return errors.New("bfc has no message of the developer in this session, so it cannot check the words; bfc setup claude adds the hook that keeps them (bfc hook prompt). Ask the developer to run it")
	case said[len(said)-1].Wake:
		return fmt.Errorf("%w; no message of the developer started this turn", core.ErrGateForPeople)
	}
	at := lastSaid(entries, words)
	if at < 0 {
		return fmt.Errorf("the developer did not write %q in this session: quote one or more whole sentences of one of their messages, word for word. When they did not ask for it, ask them", words)
	}
	v, err := resolvePlan(ctx, s, args[0])
	if err != nil {
		return err
	}
	if err := unchangedSince(ctx, s, v, entries[at]); err != nil {
		return err
	}
	if slices.Contains(confirmed, cmd.Name()) {
		if err := checkConfirm(cmd, s, r, v, entries, at, words, confirm); err != nil {
			return err
		}
	}
	if cmd.Name() == "request-changes" {
		if err := cmd.Flags().Set("message", words); err != nil {
			return err
		}
	}
	cmd.SetContext(context.WithValue(ctx, spokenKey{}, spoken{harness, strings.TrimSpace(words)}))
	return nil
}

// lastSaid returns the index of the newest message that has the words, -1
// when none has.
func lastSaid(entries []wordsEntry, words string) int {
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Text != "" && quotes(entries[i].Text, words) {
			return i
		}
	}
	return -1
}

// unchangedSince refuses a plan that is not what the developer could see
// when they sent the message e: a new one, one with another plan.md, or one
// with a Gate taken since, which the message may have been about.
func unchangedSince(ctx context.Context, s *store.Store, v index.Plan, e wordsEntry) error {
	again := "tell the developer what is there now and ask again"
	dir := core.PlanDir(v.ID)
	then, err := s.EntriesBeneath(ctx, e.Tip, dir)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("%s did not exist when the developer wrote that; %s", v.ShortID, again)
	}
	if err != nil {
		return err
	}
	tip, err := s.Tip(ctx)
	if err != nil {
		return err
	}
	now, err := s.EntriesBeneath(ctx, tip, dir)
	if err != nil {
		return err
	}
	blob := func(entries []store.Entry) string {
		i := slices.IndexFunc(entries, func(e store.Entry) bool { return e.Name == "plan.md" })
		if i < 0 {
			return ""
		}
		return entries[i].ID
	}
	if blob(then) != blob(now) {
		return fmt.Errorf("plan.md of %s changed after the developer wrote that; %s", v.ShortID, again)
	}
	known := map[string]bool{}
	for _, e := range then {
		known[e.Name] = true
	}
	events, err := readEvents(ctx, s, v.ID)
	if err != nil {
		return err
	}
	for _, ev := range events {
		if isGate(ev.Type) && !known["events/"+ev.ID.String()+".yaml"] {
			return fmt.Errorf("%s was %s after the developer wrote that; %s", v.ShortID, ev.Type, again)
		}
	}
	return nil
}

// isGate reports whether an Event of this type is written by a Gate.
func isGate(typ core.EventType) bool {
	for _, t := range gateEvents {
		if t == typ {
			return true
		}
	}
	return false
}

// checkConfirm accepts a final Gate only when the developer wrote confirm
// after bfc told the agent to ask. Otherwise it notes that it did so now and
// refuses with the question.
func checkConfirm(cmd *cobra.Command, s *store.Store, r wordsRecord, v index.Plan, entries []wordsEntry, at int, words, confirm string) error {
	ctx := cmd.Context()
	ask := cmd.Name() + " " + v.ID.String()
	asked := -1
	for i := at + 1; i < len(entries); i++ {
		if entries[i].Ask == ask {
			asked = i
		}
	}
	if asked >= 0 && strings.TrimSpace(confirm) != "" {
		if lastSaid(entries[asked:], confirm) >= 0 {
			return nil
		}
		return fmt.Errorf("the developer did not write %q after you were told to ask: quote their answer, word for word", confirm)
	}
	actor, err := currentUser(ctx, s)
	if err != nil {
		return err
	}
	// A Gate that would be refused anyway needs no question.
	if err := reviewActions[gateEvents[cmd.Name()]].check(v, actor, words); err != nil {
		return err
	}
	question := fmt.Sprintf("Close %s, %q, for good?", v.ShortID, v.Title)
	if cmd.Name() == "done" {
		question = fmt.Sprintf("Mark %s, %q, done for good?", v.ShortID, v.Title)
		warnings, err := doneWarnings(ctx, s, v)
		if err != nil {
			return err
		}
		for _, w := range warnings {
			question += " Note: " + w + "."
		}
	}
	if err := r.add(wordsEntry{At: time.Now().UTC(), Ask: ask}); err != nil {
		return err
	}
	return fmt.Errorf("nothing is written yet, because this is final. Ask the developer: %s After they answer yes, run: bfc %s %s --words %q --confirm \"<their answer, word for word>\"", question, cmd.Name(), v.ShortID, words)
}
