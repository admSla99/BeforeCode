package service

import (
	"bytes"
	"context"
	"slices"
	"sync"
	"time"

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

// WorkInterval is how often the app looks for a change of the work in the
// clone while its window is focused, and MergeInterval how often it asks
// GitHub while a plan waits for its merge, which changes nothing in the
// clone.
const (
	WorkInterval  = 5 * time.Second
	MergeInterval = time.Minute
)

// phaseMerge is the Plan phase of a plan that waits for its merge.
const phaseMerge = "merge"

// workReader reads the work of the open repository: when the window asks,
// and when the loop beside the sync loop sees that it changed.
type workReader struct {
	interval, mergeInterval time.Duration

	// mu lets one read run at a time and guards what follows.
	mu  sync.Mutex
	seq int
	// dir is the repository that local, merging and full belong to. local is
	// the last answer of bfc work --json --local, nil when the next one must
	// count as a change; merging says that a plan waited for its merge in the
	// last full answer, and full when that was asked for.
	dir     string
	local   []byte
	merging bool
	full    time.Time

	emitMu sync.Mutex
	emit   func(Work)
}

// SetWorkEmitter sets where s reports the work when it changed; the app
// emits it as the "work" event to the window.
func SetWorkEmitter(s *Service, emit func(Work)) {
	s.work.emitMu.Lock()
	defer s.work.emitMu.Unlock()
	s.work.emit = emit
}

// Work reads the work of the plans of the repository in dir with bfc work
// --json, which may ask GitHub for pull requests.
func (s *Service) Work(dir string) (Work, error) {
	r := &s.work
	r.mu.Lock()
	defer r.mu.Unlock()
	r.turnTo(dir)
	// The clone is read first, so that a change after this answer differs
	// from what the loop compares with. A failure shows in the full read.
	r.local, _ = s.localWork(dir)
	return s.fullWork(dir)
}

// turnTo forgets what is known of another repository. mu is held.
func (r *workReader) turnTo(dir string) {
	if r.dir != dir {
		r.dir, r.local, r.merging, r.full = dir, nil, false, time.Time{}
	}
}

// localWork asks for the work without GitHub.
func (s *Service) localWork(dir string) ([]byte, error) {
	return s.bfc.Run(context.Background(), dir, "work", "--json", "--local")
}

// fullWork runs bfc work --json and numbers the answer. mu is held.
func (s *Service) fullWork(dir string) (Work, error) {
	r := &s.work
	r.seq++
	r.full = time.Now()
	w, err := bfccli.JSON[Work](context.Background(), s.bfc, dir, "work", "--json")
	if err != nil {
		r.local = nil // the loop asks again
		return Work{}, err
	}
	w.Repository, w.Seq = dir, r.seq
	r.merging = slices.ContainsFunc(w.Plans, func(p WorkPlan) bool { return p.Phase != nil && p.Phase.Name == phaseMerge })
	return w, nil
}

// watchWork looks for a change of the work of dir every interval while the
// window is focused, until stop closes.
func (s *Service) watchWork(dir string, stop <-chan struct{}) {
	t := time.NewTicker(s.work.interval)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.checkWork(dir)
		}
	}
}

// focusedOn says whether the window has the focus and shows dir.
func (s *Service) focusedOn(dir string) bool {
	s.sync.mu.Lock()
	defer s.sync.mu.Unlock()
	return s.sync.focused && s.sync.dir == dir
}

// checkWork does nothing unless the window has the focus and shows dir. It
// asks the clone alone, which starts no gh, and only when the answer differs
// from the last one, or a merge may have happened on GitHub, asks for
// everything and reports it. A failure is not reported: the window keeps
// what it shows, and the next check tries again.
func (s *Service) checkWork(dir string) {
	r := &s.work
	r.mu.Lock()
	defer r.mu.Unlock()
	if !s.focusedOn(dir) { // it changed while another read ran
		return
	}
	r.turnTo(dir)
	local, err := s.localWork(dir)
	if err != nil {
		return
	}
	if r.local != nil && bytes.Equal(local, r.local) && (!r.merging || time.Since(r.full) < r.mergeInterval) {
		return
	}
	r.local = local
	w, err := s.fullWork(dir)
	if err != nil {
		return
	}
	r.emitMu.Lock()
	emit := r.emit
	r.emitMu.Unlock()
	if emit != nil {
		emit(w)
	}
}
