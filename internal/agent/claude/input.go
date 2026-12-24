package claude

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
)

// input is the standard input of a Claude Code that takes words during its
// turn (--input-format stream-json): one JSON object on each line, the prompt
// first. Tried with Claude Code 2.1.356 (testdata/README.md):
//
//   - a message is read when the running command ends, and then printed again
//     with isReplay and the uuid it was sent with;
//   - a message that comes as the turn ends gets a turn of its own;
//   - the process ends only once the input is closed and nothing is unread;
//   - an interrupt ends the turn and the command it runs, but messages that
//     are still unread then start another turn.
type input struct {
	mu sync.Mutex
	w  io.WriteCloser
	// unread has the ID of each of the words by the uuid of its message, and
	// late those that were unread at the last result too.
	unread, late map[string]string
	closed       bool
	// interrupted says that Claude Code confirmed the interrupt.
	interrupted bool
	// killed says that the interrupted turn was the last one. What the process
	// still prints belongs to a turn that nobody wanted. Only the goroutine
	// that reads the output uses it.
	killed bool
}

func newInput(w io.WriteCloser) *input {
	return &input{w: w, unread: map[string]string{}, late: map[string]string{}}
}

// feed sends the prompt of t and then its words, until the input is closed or
// the process ended.
func (in *input) feed(t agent.Task, ended <-chan struct{}) {
	in.say(newUUID(), "", t.Prompt)
	for {
		select {
		case <-ended:
			return
		case words, ok := <-t.Words:
			if !ok || !in.say(newUUID(), words.ID, words.Text) {
				return
			}
		}
	}
}

// say sends one message of the user; id is "" for the prompt. It reports
// false when the input is closed.
func (in *input) say(uuid, id, text string) bool {
	type content struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed {
		return false
	}
	if id != "" {
		in.unread[uuid] = id
	}
	in.write(map[string]any{
		"type": "user", "uuid": uuid,
		"message": map[string]any{"role": "user", "content": []content{{"text", text}}},
	})
	return true
}

// write sends one line. A process that is gone says why itself, so an error
// here is not reported.
func (in *input) write(v any) {
	if data, err := json.Marshal(v); err == nil {
		_, _ = in.w.Write(append(data, '\n'))
	}
}

func (in *input) close() {
	if !in.closed {
		in.closed = true
		_ = in.w.Close()
	}
}

// interrupt asks Claude Code to end the turn and gives it nothing more.
func (in *input) interrupt() {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed {
		return
	}
	in.write(map[string]any{"type": "control_request", "request_id": interruptID, "request": map[string]string{"subtype": "interrupt"}})
	in.close()
}

// commandEnds is how long Claude Code gets after the result of an interrupted
// turn to end the command of that turn. It prints the result first, and killed
// at once it leaves the command running (testdata/README.md).
const commandEnds = time.Second

// interruptID names the only request that bfc makes.
const interruptID = "bfc-interrupt"

// answer takes a line that Claude Code printed: it returns the Event of words
// that were read, closes the input after the result of the last turn, and
// kills p soon after an interrupted turn when unread words start another.
func (in *input) answer(lineType string, data []byte, p *os.Process) []agent.Event {
	in.mu.Lock()
	defer in.mu.Unlock()
	switch lineType {
	case "user":
		var l struct {
			UUID     string `json:"uuid"`
			IsReplay bool   `json:"isReplay"`
			Session  string `json:"session_id"`
		}
		if json.Unmarshal(data, &l) != nil || !l.IsReplay {
			return nil
		}
		id, ok := in.unread[l.UUID]
		if !ok {
			return nil
		}
		delete(in.unread, l.UUID)
		delete(in.late, l.UUID)
		return []agent.Event{{Kind: agent.Read, WordsID: id, Session: l.Session}}
	case "control_response":
		in.interrupted = true
	case "result":
		if in.interrupted && len(in.unread) > 0 {
			in.killed = true
			time.AfterFunc(commandEnds, func() { _ = p.Kill() })
			return nil
		}
		// Words that a whole turn passed by are never confirmed: do not wait
		// for them for good.
		if len(in.unread) == len(in.late) {
			in.close()
			return nil
		}
		in.late = map[string]string{}
		for uuid, id := range in.unread {
			in.late[uuid] = id
		}
	}
	return nil
}

// newUUID returns a random UUID: Claude Code takes no other name for a
// message.
func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
