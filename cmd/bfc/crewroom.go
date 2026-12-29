package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/room"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is how Crewmates get room on the computer (issue #323, ADR 0061).
// The runner and the processes of the questions start sessions side by side,
// so the starts of the clone go through one file beside the runner's others:
//
//	room.json  the Crewmates at work, those that wait in the line, and the last
//	           reading of the computer
//	room.lock  held for each change of it, briefly
//
// A Crewmate that started is not in a reading yet, so it counts with all that it
// needs until a reading that began settled later. The sessions of the runner's
// steps after the last Task wait and count like Crewmates, as <Short ID>/<step>.

const (
	// settled is how long after its start a Crewmate shows in a reading.
	settled = 10 * time.Second
	// roomEvery is how often one that waits reads the computer again, and
	// roomFresh how long a reading says something.
	roomEvery = 3 * time.Second
	roomFresh = 10 * time.Second
)

// roomLedger is the content of room.json.
type roomLedger struct {
	Working []roomEntry  `json:"working"`
	Line    []roomEntry  `json:"line"`
	Reading *roomReading `json:"reading,omitempty"`
}

// roomEntry is a Crewmate or a step at work or in the line, by its ID. At is
// since when.
type roomEntry struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
	// Token is that of the lock of the process that runs it: the runner's, or
	// that of a question. The entry means nothing once that process is gone.
	Token string `json:"token"`
}

// roomReading is a room.Reading as it is kept, taken at At, or why it failed.
type roomReading struct {
	room.Reading
	At    time.Time `json:"at"`
	Error string    `json:"error,omitempty"`
}

func (d runDir) roomFile() string { return filepath.Join(string(d), "room.json") }

func (d runDir) readRoom() (l roomLedger) {
	var data []byte
	if whileInUse(func() (err error) {
		data, err = os.ReadFile(d.roomFile())
		return err
	}) != nil || json.Unmarshal(data, &l) != nil {
		return roomLedger{} // nothing works yet, or the file is broken
	}
	return l
}

// changeRoom lets f change the ledger without what died, while no other process
// does. It is written when f says so.
func (d runDir) changeRoom(f func(l *roomLedger) (changed bool)) error {
	if err := os.MkdirAll(string(d), 0o755); err != nil {
		return err
	}
	return lockedFile(filepath.Join(string(d), "room.lock"), "the list of the crewmates at work", func() error {
		l := d.readRoom()
		pruned := l.prune(d.holds)
		if !f(&l) && !pruned {
			return nil
		}
		return writeJSON(d.roomFile(), l)
	})
}

// holds reports whether the process of the entry is alive.
func (d runDir) holds(e roomEntry) bool {
	lock := d
	if store.IsCrewID(e.ID) {
		lock = d.questionRun(e.ID)
	}
	rec, alive, err := lock.readLock(staleAfter)
	return err == nil && alive && rec.Token == e.Token
}

// prune removes the entries whose process is gone.
func (l *roomLedger) prune(alive func(roomEntry) bool) bool {
	n := len(l.Working) + len(l.Line)
	gone := func(e roomEntry) bool { return !alive(e) }
	l.Working, l.Line = slices.DeleteFunc(l.Working, gone), slices.DeleteFunc(l.Line, gone)
	return len(l.Working)+len(l.Line) != n
}

// first is the ID of the next in the line. The questions stand before the rest,
// in the order they came. Then the plans take turns: the one with the fewest at
// work is next, among equals the one that waits longest.
func (l roomLedger) first() string {
	for _, e := range l.Line {
		if store.IsCrewID(e.ID) {
			return e.ID
		}
	}
	working := map[string]int{}
	for _, e := range l.Working {
		working[shortOf(e.ID)]++
	}
	next, fewest := "", 0
	for _, e := range l.Line {
		if n := working[shortOf(e.ID)]; next == "" || n < fewest {
			next, fewest = e.ID, n
		}
	}
	return next
}

// shortOf is the Short ID in the ID of a Task or a step, as bfc-ab12 in
// bfc-ab12/T-1.
func shortOf(id string) string {
	plan, _, _ := strings.Cut(id, "/")
	return plan
}

// free reports whether one more Crewmate may start now. Without one at work the
// reading does not matter, so that the work always goes on.
func (l roomLedger) free(now time.Time) bool {
	if len(l.Working) == 0 {
		return true
	}
	r := l.Reading
	if r == nil || r.Error != "" || now.Sub(r.At) > roomFresh {
		return false
	}
	unseen := 0
	for _, e := range l.Working {
		if r.Began.Before(e.At.Add(settled)) {
			unseen++
		}
	}
	return r.Fits() > unseen
}

func byID(id string) func(roomEntry) bool { return func(e roomEntry) bool { return e.ID == id } }

// ask puts the Crewmate into the line, when it is not there, and starts it
// when it is its turn and there is room. The caller starts the session then,
// and calls leaveRoom when it ended.
func (l *roomLedger) ask(id, token string, now time.Time) (starts, changed bool) {
	i := slices.IndexFunc(l.Line, byID(id))
	if i < 0 {
		l.Line, i, changed = append(l.Line, roomEntry{ID: id, At: now, Token: token}), len(l.Line), true
	}
	if l.first() != id || !l.free(now) {
		return false, changed
	}
	l.Line = slices.Delete(l.Line, i, i+1)
	l.Working = append(l.Working, roomEntry{ID: id, At: now, Token: token})
	return true, true
}

func (d runDir) askRoom(id, token string) (starts bool, err error) {
	err = d.changeRoom(func(l *roomLedger) (changed bool) {
		starts, changed = l.ask(id, token, time.Now())
		return changed
	})
	return starts && err == nil, err
}

// leaveRoom takes the Crewmates out of the line and gives back their room.
func (d runDir) leaveRoom(ids ...string) error {
	return d.changeRoom(func(l *roomLedger) bool {
		n := len(l.Working) + len(l.Line)
		gone := func(e roomEntry) bool { return slices.Contains(ids, e.ID) }
		l.Working, l.Line = slices.DeleteFunc(l.Working, gone), slices.DeleteFunc(l.Line, gone)
		return len(l.Working)+len(l.Line) != n
	})
}

// stayInLine takes the Tasks of the plan with the Short ID short, run by the
// process with the token, out of the line that are not among ids: they cannot
// start any more. The other plans of the runner keep their places.
func (d runDir) stayInLine(token, short string, ids []string) error {
	gone := func(e roomEntry) bool {
		return e.Token == token && shortOf(e.ID) == short && !slices.Contains(ids, e.ID)
	}
	if !slices.ContainsFunc(d.readRoom().Line, gone) {
		return nil
	}
	return d.changeRoom(func(l *roomLedger) bool {
		n := len(l.Line)
		l.Line = slices.DeleteFunc(l.Line, gone)
		return len(l.Line) != n
	})
}

// roomFor reports whether one of the IDs would start now. It asks without the
// lock, so only askRoom decides.
func (d runDir) roomFor(ids []string) bool {
	if len(ids) == 0 {
		return false
	}
	l := d.readRoom()
	l.prune(d.holds)
	return slices.Contains(ids, l.first()) && l.free(time.Now())
}

// lookAround reads the computer again when the last reading is old and somebody
// works, and keeps what it found for every process of the clone. A reading that
// fails is kept as such; problem says why, once for each new reason.
func (d runDir) lookAround(ctx context.Context, read func(context.Context) (room.Reading, error)) (problem string, err error) {
	l := d.readRoom()
	if len(l.Working) == 0 || l.Reading != nil && time.Since(l.Reading.At) < roomEvery {
		return "", nil
	}
	r, rerr := read(ctx)
	if ctx.Err() != nil {
		return "", nil
	}
	next := roomReading{Reading: r, At: time.Now().UTC()}
	if rerr != nil {
		next = roomReading{Reading: room.Reading{Began: next.At}, At: next.At, Error: firstLine(rerr.Error())}
		if l.Reading == nil || l.Reading.Error != next.Error {
			problem = next.Error
		}
	}
	return problem, d.changeRoom(func(l *roomLedger) bool {
		l.Reading = &next
		return true
	})
}

// readRoomOf is how the process of the command reads the computer.
func readRoomOf(p place) func(context.Context) (room.Reading, error) {
	if p.room != nil {
		return p.room
	}
	return room.Read
}

// The words for a Crewmate that waits.
const (
	forRoom      = "for room on this computer"
	waitsForRoom = "waits " + forRoom
)

// crewWait says that a Crewmate is Queued, in bfc crew status, bfc work and bfc
// run status.
type crewWait struct {
	Reason string    `json:"reason"` // room or limit
	Since  time.Time `json:"since"`
	// Reset is when the limit resets, left out for room and when it is not
	// known.
	Reset *time.Time `json:"reset,omitempty"`
	// auto says that it goes on by itself after the limit.
	auto bool
}

func (w crewWait) core() core.CrewWait {
	return core.CrewWait{Reason: w.Reason, Since: w.Since, Reset: w.Reset, Auto: w.auto, What: w.what()}
}

func (w crewWait) what() string {
	if w.Reason == core.WaitsLimit {
		if w.auto {
			return "at " + limitText(w.Reset) + ", and goes on by itself"
		}
		return "at " + limitText(w.Reset)
	}
	return forRoom
}

// text says that it waits and for what.
func (w crewWait) text() string { return "waits " + w.what() }

// waiting are the Crewmates of the clone that are Queued and the steps of the
// runner that wait for room or at the limit, by ID.
func (d runDir) waiting() map[string]crewWait {
	l := d.readRoom()
	l.prune(d.holds)
	out := map[string]crewWait{}
	for _, e := range l.Line {
		out[e.ID] = crewWait{Reason: core.WaitsRoom, Since: *crewTime(e.At)}
	}
	m := d.readLimit()
	for _, e := range m.Waiting {
		if m.tries(e.ID) {
			continue
		}
		w := crewWait{Reason: core.WaitsLimit, Since: *crewTime(e.At), auto: d.goesOn(e.ID)}
		if m.Reset != nil {
			w.Reset = crewTime(*m.Reset)
		}
		out[e.ID] = w
	}
	return out
}

// queuedTask returns why the Task is Queued. One that somebody else claimed is
// not, although the runner has not looked at it again.
func (d runDir) queuedTask(waiting map[string]crewWait, v index.Plan, task string) (crewWait, bool) {
	w, ok := waiting[crewName(v.ShortID, task)]
	if !ok {
		return w, false
	}
	switch state := v.Status.Tasks[task].State; state {
	case core.TaskCompleted:
		return w, false
	case core.TaskClaimed:
		_, ours := d.ours(v, task)
		return w, ours
	}
	return w, true
}

// waitForRoom waits until the Crewmate for a question may start, or ctx ends.
// held says that the limit of the subscription keeps it from starting, also
// when that was reached while it waited here: then it is not in the line.
func (w *implementWork) waitForRoom(id, token string) (held bool, err error) {
	said := false
	for {
		if held, err = w.dir.holdAtLimit(id, token); err != nil || held {
			return held, errors.Join(err, w.dir.leaveRoom(id))
		}
		starts, err := w.dir.askRoom(id, token)
		if err != nil || starts {
			if said {
				w.say("%s has room now.", id)
			}
			return false, err
		}
		if !said {
			said = true
			w.say("%s %s.", id, waitsForRoom)
		}
		problem, err := w.dir.lookAround(w.ctx, readRoomOf(placeOf(w.cmd)))
		if err != nil {
			return false, err
		}
		if problem != "" {
			w.say("%s", unreadRoom(problem))
		}
		select {
		case <-w.ctx.Done():
			return false, w.ctx.Err()
		case <-time.After(stopPoll):
		}
	}
}

// unreadRoom says what a reading that failed means.
func unreadRoom(problem string) string {
	return problem + "; until it can be read, a crewmate starts only when no other works."
}

// watchRoom reads the computer for the Tasks that wait while the runner works,
// until ctx ends, and sends each new reason why that fails.
func (w *implementWork) watchRoom(ctx context.Context, token string, problems chan<- string) {
	read := readRoomOf(placeOf(w.cmd))
	tick := time.NewTicker(stopPoll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if !slices.ContainsFunc(w.dir.readRoom().Line, func(e roomEntry) bool { return e.Token == token }) {
			continue
		}
		problem, err := w.dir.lookAround(ctx, read)
		if err != nil {
			problem = "the reading of the computer could not be kept: " + err.Error()
		}
		if problem != "" {
			select {
			case problems <- problem:
			case <-ctx.Done():
			}
		}
	}
}
