package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/index"
)

// This file is what the runner (ADR 0037) keeps in the clone's git
// directory, in beforecode/run/ beside the worktrees: its lock, the plans
// handed to it, and for each plan its state, its stop marker and, for each
// Task, the session it runs and its log. None of it is in the Plans ref: a
// session ID or a lock means something only in this clone.
//
//	lock                    the runner that is alive; its mtime is its heartbeat
//	runner.log              what a runner started with --background prints
//	queue/<Short ID>        a plan handed to the live runner
//	<Short ID>/state.json   what the runner did with the plan last
//	<Short ID>/stop         asks the runner to stop the plan's sessions
//	<Short ID>/T-<n>.json   the session of a Task, and its worktree
//	<Short ID>/T-<n>.log    the whole output of the Task's sessions
//	<Short ID>/T-<n>.*      what is said to its Crewmate (crewwords.go), what it
//	                        reports (crewreport.go) and cost (crewcost.go)
//	crew/<ID>.*             the same of a Crewmate for a question (crewquestion.go)
//	room.json, limit.json   the Crewmates at work and in the line (crewroom.go),
//	                        and what waits at the limit (crewlimit.go)
//	<Short ID>/pull-request.log  the session that opens the pull request

// runDirName is where the runner keeps its files, beneath the git common
// directory.
const runDirName = "beforecode/run"

// runDir is the directory of the runner's files in one clone.
type runDir string

func (d runDir) lock() string             { return filepath.Join(string(d), "lock") }
func (d runDir) queue() string            { return filepath.Join(string(d), "queue") }
func (d runDir) runnerLog() string        { return filepath.Join(string(d), "runner.log") }
func (d runDir) plan(short string) string { return filepath.Join(string(d), short) }
func (d runDir) stop(short string) string { return filepath.Join(d.plan(short), "stop") }
func (d runDir) state(short string) string {
	return filepath.Join(d.plan(short), "state.json")
}
func (d runDir) taskLog(short, task string) string {
	return filepath.Join(d.plan(short), task+".log")
}
func (d runDir) taskRecord(short, task string) string {
	return filepath.Join(d.plan(short), task+".json")
}

// shortIDName is what a Short ID looks like as a file name; it keeps a
// name from the command line out of the paths the runner writes.
var shortIDName = regexp.MustCompile(`^bfc-[0-9a-z]+$`)

// heartbeat and staleAfter are how often a runner touches its lock and how
// long a lock may go untouched before another runner takes it over. A
// machine that slept longer than staleAfter loses its runner to the next
// start, and the sleeper notices at its next beat and ends.
const (
	heartbeat  = 2 * time.Second
	staleAfter = 20 * time.Second
)

// lockRecord is the content of the lock: who holds it.
type lockRecord struct {
	PID     int       `json:"pid"`
	Token   string    `json:"token"`
	Started time.Time `json:"started"`
}

// runLock is the lock a runner holds.
type runLock struct {
	dir      runDir
	token    string
	pid      int
	stopBeat context.CancelFunc
}

// errLockLost cancels a runner whose lock another runner took over.
var errLockLost = errors.New("another runner took over the lock of this clone")

// readLock returns the holder of the lock and whether it is alive, that is
// touched within stale. A missing lock has no holder.
func (d runDir) readLock(stale time.Duration) (rec lockRecord, alive bool, err error) {
	info, err := os.Stat(d.lock())
	if errors.Is(err, os.ErrNotExist) {
		return lockRecord{}, false, nil
	}
	if err != nil {
		return lockRecord{}, false, err
	}
	data, err := os.ReadFile(d.lock())
	if err != nil {
		return lockRecord{}, false, err
	}
	_ = json.Unmarshal(data, &rec) // an unreadable lock is a stale one
	return rec, rec.Token != "" && time.Since(info.ModTime()) < stale, nil
}

// acquire takes the lock, taking over a stale one. When a live runner holds
// it, acquire returns that runner's record and a nil lock.
func (d runDir) acquire(pid int, stale time.Duration) (*runLock, lockRecord, error) {
	if err := os.MkdirAll(string(d), 0o755); err != nil {
		return nil, lockRecord{}, err
	}
	token := ulid.Make().String()
	data, err := json.Marshal(lockRecord{PID: pid, Token: token, Started: time.Now().UTC()})
	if err != nil {
		return nil, lockRecord{}, err
	}
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(d.lock(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, werr := f.Write(data)
			if cerr := f.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				_ = os.Remove(d.lock())
				return nil, lockRecord{}, werr
			}
			return &runLock{dir: d, token: token, pid: pid}, lockRecord{}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, lockRecord{}, err
		}
		rec, alive, err := d.readLock(stale)
		if err != nil {
			return nil, lockRecord{}, err
		}
		if alive {
			return nil, rec, nil
		}
		// A stale lock: its runner is gone. Removing it can race with another
		// runner doing the same; the loser sees the winner's lock on the
		// next create, or loses it at its next beat.
		_ = os.Remove(d.lock())
	}
	rec, _, _ := d.readLock(stale)
	return nil, rec, nil
}

// owns says whether the lock on disk is still this runner's.
func (l *runLock) owns() bool {
	rec, _, err := l.dir.readLock(time.Hour)
	return err == nil && rec.Token == l.token
}

// beat keeps the lock alive until ctx ends. When the lock is no longer this
// runner's it calls lost.
func (l *runLock) beat(ctx context.Context, every time.Duration, lost func()) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if ctx.Err() != nil {
				return
			}
			if !l.owns() {
				lost()
				return
			}
			now := time.Now()
			_ = os.Chtimes(l.dir.lock(), now, now)
		}
	}
}

// keepAlive starts the heartbeat of the lock. release ends it, so that the
// beat of a lock given up never judges the next lock this runner takes.
func (l *runLock) keepAlive(ctx context.Context, every time.Duration, lost func()) {
	ctx, l.stopBeat = context.WithCancel(ctx)
	go l.beat(ctx, every, lost)
}

// release removes the lock when it is still this runner's.
func (l *runLock) release() {
	if l.stopBeat != nil {
		l.stopBeat()
	}
	if l.owns() {
		_ = os.Remove(l.dir.lock())
	}
}

// handOver gives a plan to the live runner: it looks at the queue every
// stopPoll and before it ends, and starts a plan that does not run yet.
func (d runDir) handOver(short string) error {
	if err := os.MkdirAll(d.queue(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d.queue(), short), nil, 0o600)
}

// queued lists the Short IDs handed over, oldest name first.
func (d runDir) queued() []string {
	entries, _ := os.ReadDir(d.queue())
	var out []string
	for _, e := range entries {
		if shortIDName.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// unqueue takes a plan off the queue.
func (d runDir) unqueue(short string) { _ = os.Remove(filepath.Join(d.queue(), short)) }

// Plan run states in state.json.
const (
	runWaiting  = "waiting"  // handed over, not started
	runRunning  = "running"  // the runner works on it
	runStopped  = "stopped"  // bfc run stop, or a Task its agent could not finish
	runFailed   = "failed"   // a session failed; its Task was released
	runBlocked  = "blocked"  // the Change review still has blocking Review findings after its last fix round
	runAsking   = "asking"   // a Task is Blocked: its agent asked the plan author and waits for the answer (#224)
	runFinished = "finished" // every Task is merged; the pull request step ran
	runLimit    = "limit"    // work of it waits at the limit of the subscription (crewlimit.go)
	runIdle     = "idle"     // nothing the runner may run: a Task runs elsewhere, or a merge waits
)

// planState is what the runner last did with a plan.
type planState struct {
	Plan    string `json:"plan"`
	ShortID string `json:"short_id"`
	State   string `json:"state"`
	Message string `json:"message,omitempty"`
	// Step is the work after the last Task the runner is at, one of
	// core.StepChangeReview and core.StepPullRequest; "" before it, once the
	// run ended, and from an older bfc.
	Step string `json:"step,omitempty"`
	// Interrupted says that the runner's own end stopped the plan, not bfc run
	// stop: the next runner goes on with it.
	Interrupted bool      `json:"interrupted,omitempty"`
	At          time.Time `json:"at"`
}

func (d runDir) writeState(st planState) error {
	if err := os.MkdirAll(d.plan(st.ShortID), 0o755); err != nil {
		return err
	}
	st.At = time.Now().UTC()
	return writeJSON(d.state(st.ShortID), st)
}

// readState returns the state of a plan, false when the runner never saw it.
func (d runDir) readState(short string) (planState, bool) {
	var data []byte
	if whileInUse(func() (err error) {
		data, err = os.ReadFile(d.state(short))
		return err
	}) != nil {
		return planState{}, false
	}
	var st planState
	if json.Unmarshal(data, &st) != nil {
		return planState{}, false
	}
	return st, true
}

// stateShorts lists the plans the runner has a state for.
func (d runDir) stateShorts() []string {
	entries, _ := os.ReadDir(string(d))
	var out []string
	for _, e := range entries {
		if e.IsDir() && shortIDName.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// unfinished lists the plans a runner that is gone left to go on with: those
// it was running when it was killed, and those its interrupt stopped.
func (d runDir) unfinished() []string {
	return slices.DeleteFunc(d.stateShorts(), func(short string) bool {
		st, ok := d.readState(short)
		return !ok || st.State != runRunning && !st.Interrupted
	})
}

// taskRecord is what the runner keeps of one Task it claimed: the session
// to resume and the worktree it works in. Its existence is also how the
// runner knows the Claim is its own: it runs only the Claims it made.
type taskRecord struct {
	// Event is the ID of the Claim the runner made. A record outlives a
	// Claim released by hand, so it vouches only for the Claim it names;
	// it is empty between the write before the Claim and learning the Claim.
	Model    string    `json:"model,omitempty"`
	Event    string    `json:"event,omitempty"`
	Session  string    `json:"session,omitempty"`
	Worktree string    `json:"worktree"`
	Claimed  time.Time `json:"claimed"`
	// SentBack says that the session got its one more turn for a report or a
	// commit that was missing.
	SentBack bool `json:"sent_back,omitempty"`
	// Conflict is the last merge of the Task that conflicted, nil without one.
	Conflict *mergeConflict `json:"conflict,omitempty"`
	// Question is that of a Crewmate without a Task (crewquestion.go).
	Question *crewQuestion `json:"question,omitempty"`
}

// mergeConflict is a merge into the plan branch that conflicted. ID is a ULID
// of that moment: only a later reading is of the resolved work.
type mergeConflict struct {
	ID    string   `json:"id"`
	Files []string `json:"files"`
}

func (d runDir) readRecord(short, task string) (taskRecord, bool) {
	var data []byte
	if whileInUse(func() (err error) {
		data, err = os.ReadFile(d.taskRecord(short, task))
		return err
	}) != nil {
		return taskRecord{}, false
	}
	var rec taskRecord
	if json.Unmarshal(data, &rec) != nil {
		return taskRecord{}, false
	}
	return rec, true
}

func (d runDir) writeRecord(short, task string, rec taskRecord) error {
	if err := os.MkdirAll(d.plan(short), 0o755); err != nil {
		return err
	}
	return writeJSON(d.taskRecord(short, task), rec)
}

// ours says whether the Claim on task in v is one this runner made: a record
// of the Task exists and names the Claim that holds it.
func (d runDir) ours(v index.Plan, task string) (taskRecord, bool) {
	rec, ok := d.readRecord(v.ShortID, task)
	if !ok {
		return rec, false
	}
	return rec, rec.Event == "" || rec.Event == v.Status.Tasks[task].Claim.Event.String()
}

// dropRecord forgets the session of a Task whose Claim is given up. Words that
// were not read stay for the next one.
func (d runDir) dropRecord(short, task string) {
	_ = os.Remove(d.taskRecord(short, task))
	d.dropMarks(short, task)
}

// dropMarks forgets why the Crewmate of an earlier Claim waited.
func (d runDir) dropMarks(short, task string) {
	_ = os.Remove(d.mark(short, task))
	_ = os.Remove(d.stuckMark(short, task))
	_ = os.Remove(d.helped(short, task))
}

// requestStop asks the runner to stop the plan.
func (d runDir) requestStop(short string) error {
	if err := os.MkdirAll(d.plan(short), 0o755); err != nil {
		return err
	}
	return os.WriteFile(d.stop(short), nil, 0o600)
}

// stopRequested says whether bfc run stop asked for the plan to stop.
func (d runDir) stopRequested(short string) bool {
	_, err := os.Stat(d.stop(short))
	return err == nil
}

func (d runDir) clearStop(short string) { _ = os.Remove(d.stop(short)) }

// describeHolder is the line status and the hand-over print for a live
// runner.
func describeHolder(rec lockRecord) string {
	return fmt.Sprintf("the runner of this clone (process %d, since %s)", rec.PID, rec.Started.Local().Format("15:04"))
}
