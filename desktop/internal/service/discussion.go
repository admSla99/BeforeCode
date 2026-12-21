package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// Message is a Message of the Discussion as bfc show --json prints it
// under messages, and as bfc comment, bfc ask and bfc reply print the one
// they wrote.
type Message struct {
	ID          string   `json:"id"`
	Author      Person   `json:"author"`
	At          string   `json:"at"`
	Agent       string   `json:"agent"`
	To          []string `json:"to"`
	ReplyTo     string   `json:"reply_to"`
	Ref         string   `json:"ref"`
	Options     []string `json:"options"`
	Recommended *string  `json:"recommended"`
	Skipped     bool     `json:"skipped"`
	Body        string   `json:"body"`
	// Answered is set for a Question only.
	Answered  *bool   `json:"answered"`
	SkippedBy *Person `json:"skipped_by"`
}

// Comment writes a comment that addresses nobody on the plan id, on the
// part ref names or, with ref "", on the whole plan (bfc comment).
func (s *Service) Comment(dir, id, ref, body string) (Message, error) {
	args := []string{"comment", id}
	if ref != "" {
		args = append(args, "--ref", ref)
	}
	return s.write(dir, append(args, "-m", body, "--json"), false)
}

// Ask writes a new Thread that is a Question to the addressees (email
// addresses or ai) on the plan id, about ref when it is not "" (bfc ask).
func (s *Service) Ask(dir, id string, to []string, ref, body string) (Message, error) {
	args := []string{"ask", id, "--to", strings.Join(to, ",")}
	if ref != "" {
		args = append(args, "--ref", ref)
	}
	return s.write(dir, append(args, "-m", body, "--json"), false)
}

// Reply replies to the Message with this ULID; with addressees the reply
// is also a Question in the Thread (bfc reply --to).
// The First mate wakes after it: it may be the answer it waits on.
func (s *Service) Reply(dir, messageID string, to []string, body string) (Message, error) {
	args := []string{"reply", messageID}
	if len(to) > 0 {
		args = append(args, "--to", strings.Join(to, ","))
	}
	return s.write(dir, append(args, "-m", body, "--json"), true)
}

// write runs a command that writes one Message and prints it, then starts
// a sync so others see it; wake also wakes the First mate.
func (s *Service) write(dir string, args []string, wake bool) (Message, error) {
	m, err := bfccli.JSON[Message](context.Background(), s.bfc, dir, args...)
	if err != nil {
		return Message{}, err
	}
	if wake {
		go s.syncAndWake(dir)
	} else {
		go s.SyncNow(dir)
	}
	return m, nil
}

func jsonUnmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }
