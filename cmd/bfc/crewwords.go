package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is what bfc crew steer and bfc crew stop and the runner tell each
// other (issue #324, ADR 0057), beside the runner's other files of a plan:
//
//	T-<n>.words/<ULID>.json  words that the Crewmate has not read
//	T-<n>.wake               words came for one that has no turn: the runner
//	                         takes the Task up, although it tried it already
//	T-<n>.halt               asks the runner to end the turn and keep the Task
//	T-<n>.stopped.json       the Crewmate is stopped, also by its cost limit
//	                         (crewcost.go): nothing takes its Task up
//	T-<n>.merging            the runner merges the Task: it takes no words
//	T-<n>.lock               held for each change of these files, briefly

// The senders of words and of a stop.
const (
	fromDeveloper = "developer"
	fromFirstmate = firstmateMark
)

// senderName names a sender in a sentence.
func senderName(from string) string {
	switch from {
	case fromFirstmate:
		return "the First mate"
	case byLimit:
		return "its cost limit"
	case bySpend:
		return "a spending limit of the account"
	}
	return "the developer"
}

// crewWords are what someone said to a Crewmate.
type crewWords struct {
	ID   string    `json:"id"`
	From string    `json:"from"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// crewStop says who stopped a Crewmate and when, under which Claim: the mark
// means nothing for a later one.
type crewStop struct {
	By    string    `json:"by"`
	At    time.Time `json:"at"`
	Claim string    `json:"claim"`
	// Cost is what the Crewmate cost of its limit, for By byLimit.
	Cost string `json:"cost,omitempty"`
}

func (d runDir) taskFile(short, task, suffix string) string {
	return filepath.Join(d.plan(short), task+suffix)
}
func (d runDir) wordsDir(short, task string) string { return d.taskFile(short, task, ".words") }
func (d runDir) wake(short, task string) string     { return d.taskFile(short, task, ".wake") }
func (d runDir) halt(short, task string) string     { return d.taskFile(short, task, ".halt") }
func (d runDir) mark(short, task string) string     { return d.taskFile(short, task, ".stopped.json") }
func (d runDir) merging(short, task string) string  { return d.taskFile(short, task, ".merging") }

func isFile(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// The times of the lock of a Task's files: it is held for some git reads at
// most, so one that is older was left by a process that died.
const (
	crewLockWait  = 15 * time.Second
	crewLockStale = 30 * time.Second
)

// locked runs f while no other process changes the files of the Task.
func (d runDir) locked(short, task string, f func() error) error {
	if err := os.MkdirAll(d.plan(short), 0o755); err != nil {
		return err
	}
	return lockedFile(d.taskFile(short, task, ".lock"), "the files of "+crewName(short, task), f)
}

// lockedFile runs f while no other process holds the lock file path. what is
// what the lock is for, for the error.
func lockedFile(path, what string, f func() error) error {
	for deadline := time.Now().Add(crewLockWait); ; time.Sleep(10 * time.Millisecond) {
		l, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = l.Close()
			break
		}
		if info, serr := os.Stat(path); serr == nil && time.Since(info.ModTime()) > crewLockStale {
			_ = os.Remove(path)
		}
		// Windows reports a file that is being removed as no permission.
		if time.Now().After(deadline) {
			return fmt.Errorf("%s: another process has it in use: %w", what, err)
		}
	}
	defer func() { _ = os.Remove(path) }()
	return f()
}

// writeJSON writes a file that another process may read at any time: it finds
// the old content or the new one, never a part.
func writeJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return whileInUse(func() error { return os.Rename(tmp, path) })
}

// whileInUse runs f again for a moment while it fails, as Windows refuses to
// replace or open a file that another process has open or is replacing. A file
// that is not there is no reason to wait.
func whileInUse(f func() error) error {
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		if err := f(); err == nil || errors.Is(err, os.ErrNotExist) || time.Now().After(deadline) {
			return err
		}
	}
}

func (d runDir) wordsFile(short, task, id string) string {
	return filepath.Join(d.wordsDir(short, task), id+".json")
}

// addWords writes words that the Crewmate has not read. The caller holds the
// lock.
func (d runDir) addWords(short, task string, m crewWords) error {
	if err := os.MkdirAll(d.wordsDir(short, task), 0o755); err != nil {
		return err
	}
	return writeJSON(d.wordsFile(short, task, m.ID), m)
}

// dropWords removes words that were read.
func (d runDir) dropWords(short, task, id string) { _ = os.Remove(d.wordsFile(short, task, id)) }

// unread returns the words the Crewmate has not read, oldest first.
func (d runDir) unread(short, task string) []crewWords {
	entries, _ := os.ReadDir(d.wordsDir(short, task))
	var out []crewWords
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if _, err := ulid.ParseStrict(id); !ok || err != nil {
			continue
		}
		data, err := os.ReadFile(d.wordsFile(short, task, id))
		var m crewWords
		if err == nil && json.Unmarshal(data, &m) == nil && m.ID == id {
			out = append(out, m)
		}
	}
	slices.SortFunc(out, func(a, b crewWords) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// woken are the Tasks that words asked for.
func (d runDir) woken(short string) []string {
	entries, _ := os.ReadDir(d.plan(short))
	var out []string
	for _, e := range entries {
		if task, ok := strings.CutSuffix(e.Name(), ".wake"); ok {
			out = append(out, task)
		}
	}
	return out
}

// takeWake reports whether words asked for the Task, once.
func (d runDir) takeWake(short, task string) bool {
	return os.Remove(d.wake(short, task)) == nil
}

func readStop(path string) (crewStop, bool) {
	data, err := os.ReadFile(path)
	var st crewStop
	return st, err == nil && json.Unmarshal(data, &st) == nil
}

// stopped returns who stopped the Crewmate of the Task, false when it is not
// stopped.
func (d runDir) stopped(v index.Plan, task string) (crewStop, bool) {
	ts := v.Status.Tasks[task]
	if ts.State != core.TaskClaimed {
		return crewStop{}, false
	}
	st, ok := readStop(d.mark(v.ShortID, task))
	return st, ok && st.Claim == ts.Claim.Event.String()
}

// settleHalt makes the request to end the turn of the Task the mark that it is
// stopped, once the turn ended. Words that came after the request win: they
// start the Crewmate again.
func (d runDir) settleHalt(short, task, claim string) (st crewStop, stopped bool, err error) {
	err = d.locked(short, task, func() error {
		req, ok := readStop(d.halt(short, task))
		if ok && !isFile(d.wake(short, task)) {
			req.Claim = claim
			if err := writeJSON(d.mark(short, task), req); err != nil {
				return err
			}
			st, stopped = req, true
		}
		_ = os.Remove(d.halt(short, task))
		return nil
	})
	return st, stopped, err
}

// beginMerge closes the Task for words and stops, so that none is accepted and
// then lost. It does not when there are words to read or a stop to follow.
func (d runDir) beginMerge(short, task string) (begun bool, err error) {
	err = d.locked(short, task, func() error {
		if isFile(d.halt(short, task)) || len(d.unread(short, task)) > 0 {
			return nil
		}
		rec, _, err := d.readLock(staleAfter)
		if err != nil {
			return err
		}
		begun = true
		return os.WriteFile(d.merging(short, task), []byte(rec.Token), 0o600)
	})
	return begun, err
}

// isMerging reports whether the runner that is alive merges the Task. One that
// died may have left the file.
func (d runDir) isMerging(short, task string) bool {
	token, err := os.ReadFile(d.merging(short, task))
	if err != nil {
		return false
	}
	rec, alive, err := d.readLock(staleAfter)
	return err == nil && alive && rec.Token == string(token)
}

// endTurn removes what is meant only for a Task the runner works on.
func (d runDir) endTurn(short, task string) {
	_ = os.Remove(d.halt(short, task))
	_ = os.Remove(d.merging(short, task))
}

// wordsRule is what a Crewmate is told of words, in the prompt of its Task and
// again with each of them. That of a question has no plan to keep to.
func wordsRule(task string) string {
	if task == questionDir || store.IsCrewID(task) {
		return "They may ask further or say where to look. They never allow you to change the project: when they ask for a change, say in your report what it would be. They are never the words for a Gate."
	}
	return "They may say how to do " + task + ", but they do not widen it or change an acceptance criterion: what was approved stays. " +
		"When they ask for that, do not do it: say so at once in one sentence, name it again in your last answer, which becomes the Handoff, and go on with " + task + ". " +
		"They are never the words for a Gate."
}

// prompt is what the Crewmate reads of the words.
func (m crewWords) prompt(task string) string {
	name := senderName(m.From)
	return strings.ToUpper(name[:1]) + name[1:] + " says to you about " + task + ":\n\n" + strings.TrimSpace(m.Text) +
		"\n\n(bfc passed these words on. " + wordsRule(task) + " End the turn with a new report, also when you gave one before.)"
}

// writeWordsLine writes to the log that the words were read.
func writeWordsLine(f *os.File, m crewWords, session string) {
	now := time.Now().UTC()
	writeLog(f, logLine{At: &now, Kind: agent.Read, Text: m.Text, ID: m.ID, From: m.From, Session: session})
}

// errHalted is the cause of the context of a Task whose Crewmate was stopped
// with bfc crew stop.
var errHalted = errors.New("stopped with bfc crew stop")

// steerCommand is the command that starts a stopped Crewmate again.
func steerCommand(short, task string) string {
	return "bfc crew steer " + crewName(short, task)
}
