package service

import (
	"context"
	"sync"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// Work is what bfc work --json says of all plans, for the Tasks pane.
type Work struct {
	Repository string `json:"repository"`
	// Seq grows with each read, so that the window never replaces an answer
	// with an older one.
	Seq    int        `json:"seq"`
	Viewer Person     `json:"viewer"`
	Plans  []WorkPlan `json:"plans"`
}

// WorkPlan is one plan of bfc work --json.
type WorkPlan struct {
	ShortID string `json:"short_id"`
	Title   string `json:"title"`
	State   string `json:"state"`
	// Phase is nil for a plan that is neither approved nor in progress.
	Phase *WorkPhase `json:"phase"`
	Tasks []WorkTask `json:"tasks"`
	Steps []WorkStep `json:"steps"`
}

// WorkPhase is the Plan phase, decided by bfc.
type WorkPhase struct {
	Name    string   `json:"name"`
	Message string   `json:"message"`
	WaitsOn []Person `json:"waits_on"`
	Command string   `json:"command"`
}

// WorkTask is a Task with since when it has its state and the Tasks it
// waits for.
type WorkTask struct {
	ID       string   `json:"id"`
	Text     string   `json:"text"`
	State    string   `json:"state"`
	Holder   *Person  `json:"holder"`
	Agent    string   `json:"agent"`
	Since    *string  `json:"since"`
	WaitsFor []string `json:"waits_for"`
}

// WorkStep is the Change review or the pull request after the last Task.
type WorkStep struct {
	Step    string `json:"step"`
	State   string `json:"state"`
	Round   int    `json:"round"`
	Verdict string `json:"verdict"`
	Number  int    `json:"number"`
}

// workReader runs one full bfc work at a time and numbers the answers.
type workReader struct {
	mu  sync.Mutex
	seq int
}

// Work reads the work of the plans of the repository in dir with bfc work
// --json, which may ask GitHub for pull requests.
func (s *Service) Work(dir string) (Work, error) {
	s.work.mu.Lock()
	defer s.work.mu.Unlock()
	s.work.seq++
	w, err := bfccli.JSON[Work](context.Background(), s.bfc, dir, "work", "--json")
	if err != nil {
		return Work{}, err
	}
	w.Repository, w.Seq = dir, s.work.seq
	return w, nil
}
