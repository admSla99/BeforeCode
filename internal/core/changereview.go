package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"go.yaml.in/yaml/v3"
)

// The severities of a Review finding and the verdicts of a Change review
// (ADR 0040).
const (
	ReviewBlocking = "blocking"
	ReviewAdvice   = "advice"

	// VerdictPass is a review without blocking Review findings, VerdictBlocking
	// one with at least one, and VerdictFailed a round whose answer bfc could
	// not read: it judged nothing.
	VerdictPass     = "pass"
	VerdictBlocking = "blocking"
	VerdictFailed   = "failed"
)

// MaxFixRounds is how many fix sessions follow blocking Review findings
// before the plan is Blocked (ADR 0040); the review after the last one is
// the final round.
const MaxFixRounds = 3

// ReviewFinding is a problem a Change review reports in the code. It is not
// a Finding of the plan check (CONTEXT.md).
type ReviewFinding struct {
	Severity string `yaml:"severity" json:"severity"`
	File     string `yaml:"file,omitempty" json:"file,omitempty"`
	Line     int    `yaml:"line,omitempty" json:"line,omitempty"`
	Text     string `yaml:"text" json:"text"`
}

// ChangeReview is one round of a Change review, stored as
// plans/<plan ULID>/reviews/<review ULID>.md (ADR 0040, ADR 0013 section 8).
type ChangeReview struct {
	ID     ulid.ULID // from the file name
	Author Person
	At     time.Time
	Agent  string
	// Model is the model the reviewer ran on, "" when none was named.
	Model string
	// Round counts the reviews since the last passing one, from 1.
	Round   int
	Verdict string
	// Head and Base are the commits of the plan branch and of its base that
	// the round read; the next round reads what changed since Head.
	Head, Base string
	// PlanBlob is the object ID of the plan.md the round read.
	PlanBlob string
	Findings []ReviewFinding
	// Summary is the reviewer's summary, or for a failed round why it failed.
	Summary string
}

// ReviewPath is the file of the Change review of the plan with ULID plan.
func ReviewPath(plan, review ulid.ULID) string {
	return PlanDir(plan) + "/reviews/" + review.String() + ".md"
}

// Blocking returns the blocking Review findings of the review.
func (r ChangeReview) Blocking() []ReviewFinding { return blockingOf(r.Findings) }

func blockingOf(fs []ReviewFinding) []ReviewFinding {
	var out []ReviewFinding
	for _, f := range fs {
		if f.Severity == ReviewBlocking {
			out = append(out, f)
		}
	}
	return out
}

type reviewFile struct {
	Author   Person          `yaml:"author"`
	At       time.Time       `yaml:"at"`
	Agent    string          `yaml:"agent,omitempty"`
	Model    string          `yaml:"model,omitempty"`
	Round    int             `yaml:"round"`
	Verdict  string          `yaml:"verdict"`
	HeadSHA  string          `yaml:"head_sha"`
	BaseSHA  string          `yaml:"base_sha"`
	PlanBlob string          `yaml:"plan_blob"`
	Findings []ReviewFinding `yaml:"findings"`
}

// EncodeChangeReview returns the file content of r, with LF line endings.
func EncodeChangeReview(r ChangeReview) []byte {
	findings := r.Findings
	if findings == nil {
		findings = []ReviewFinding{}
	}
	var b bytes.Buffer
	b.WriteString("---\n")
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	err := enc.Encode(reviewFile{
		Author: r.Author, At: r.At.UTC().Truncate(time.Second), Agent: r.Agent, Model: r.Model,
		Round: r.Round, Verdict: r.Verdict, HeadSHA: r.Head, BaseSHA: r.Base, PlanBlob: r.PlanBlob, Findings: findings,
	})
	if err != nil {
		panic(err) // plain strings and numbers always encode
	}
	b.WriteString("---\n\n" + strings.TrimSpace(strings.ReplaceAll(r.Summary, "\r\n", "\n")) + "\n")
	return b.Bytes()
}

// ParseChangeReview reads the review with the given ID from its file
// content. It fails when the front matter is missing or broken, lacks the
// author, time, round or commits, names a verdict that its Review findings
// contradict, or has a Review finding with an unknown severity or no text.
func ParseChangeReview(id ulid.ULID, data []byte) (ChangeReview, error) {
	fail := func(err error) (ChangeReview, error) { return ChangeReview{}, fmt.Errorf("review %s: %w", id, err) }
	fm, body, ok := splitFrontMatter(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	if !ok {
		return fail(errors.New("front matter between two --- lines is missing"))
	}
	var f reviewFile
	if err := yaml.Unmarshal(fm, &f); err != nil {
		return fail(err)
	}
	switch {
	case f.Author.Email == "" || f.At.IsZero():
		return fail(errors.New("author email and at are required"))
	case f.Round < 1:
		return fail(errors.New("round must be 1 or more"))
	case f.HeadSHA == "" || f.BaseSHA == "" || f.PlanBlob == "":
		return fail(errors.New("head_sha, base_sha and plan_blob are required"))
	}
	if err := checkVerdict(f.Verdict, f.Findings); err != nil {
		return fail(err)
	}
	return ChangeReview{
		ID: id, Author: f.Author, At: f.At, Agent: f.Agent, Model: f.Model, Round: f.Round, Verdict: f.Verdict,
		Head: f.HeadSHA, Base: f.BaseSHA, PlanBlob: f.PlanBlob, Findings: f.Findings, Summary: strings.TrimSpace(string(body)),
	}, nil
}

// checkVerdict reports why a verdict does not follow from its Review
// findings: the severities are known, each has text, and the verdict is
// blocking exactly when one finding is.
func checkVerdict(verdict string, fs []ReviewFinding) error {
	for i, f := range fs {
		switch {
		case f.Severity != ReviewBlocking && f.Severity != ReviewAdvice:
			return fmt.Errorf("finding %d: severity %q is not %s or %s", i+1, f.Severity, ReviewBlocking, ReviewAdvice)
		case strings.TrimSpace(f.Text) == "":
			return fmt.Errorf("finding %d has no text", i+1)
		case f.Line < 0:
			return fmt.Errorf("finding %d: line %d is negative", i+1, f.Line)
		}
	}
	switch verdict {
	case VerdictFailed:
		if len(fs) > 0 {
			return errors.New("a failed review judged nothing and has no findings")
		}
	case VerdictPass:
		if len(blockingOf(fs)) > 0 {
			return errors.New("the verdict is pass, but a finding is blocking")
		}
	case VerdictBlocking:
		if len(blockingOf(fs)) == 0 {
			return errors.New("the verdict is blocking, but no finding is")
		}
	default:
		return fmt.Errorf("verdict %q is not %s, %s or %s", verdict, VerdictPass, VerdictBlocking, VerdictFailed)
	}
	return nil
}

// ReviewAnswer is what the reviewer's final answer says, as bfc reads it.
type ReviewAnswer struct {
	Verdict  string          `json:"verdict"`
	Summary  string          `json:"summary"`
	Findings []ReviewFinding `json:"findings"`
}

// Blocking returns the blocking Review findings of the answer.
func (a ReviewAnswer) Blocking() []ReviewFinding { return blockingOf(a.Findings) }

var lastJSONFence = regexp.MustCompile("(?s).*```json[ \t]*\r?\n(.*?)\r?\n[ \t]*```")

// ParseReviewAnswer reads the answer of a reviewer: the JSON object itself,
// or a reply whose last json fence holds it. It refuses an object with an
// unknown field, without a summary, or whose verdict its findings
// contradict; the round is then a failed one.
func ParseReviewAnswer(text string) (ReviewAnswer, error) {
	data := []byte(strings.TrimSpace(text))
	if !bytes.HasPrefix(data, []byte("{")) {
		m := lastJSONFence.FindSubmatch(data)
		if m == nil {
			return ReviewAnswer{}, errors.New("the answer is neither a JSON object nor a reply that ends with one in a ```json fence")
		}
		data = m[1]
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var a ReviewAnswer
	if err := dec.Decode(&a); err != nil {
		return ReviewAnswer{}, fmt.Errorf("the answer is not the expected JSON: %w", err)
	}
	if strings.TrimSpace(a.Summary) == "" {
		return ReviewAnswer{}, errors.New("the answer has no summary")
	}
	if a.Verdict == VerdictFailed {
		return ReviewAnswer{}, errors.New("a reviewer answers pass or blocking")
	}
	if err := checkVerdict(a.Verdict, a.Findings); err != nil {
		return ReviewAnswer{}, err
	}
	return a, nil
}

// NextReviewRound returns the round of the next review of a plan whose
// reviews so far are rs in ULID order: one more than the reviews since the
// last passing one. A failed round judged nothing and is not counted.
func NextReviewRound(rs []ChangeReview) int {
	n := 0
	for _, r := range rs {
		switch r.Verdict {
		case VerdictPass:
			n = 0
		case VerdictBlocking:
			n++
		}
	}
	return n + 1
}

// FixAllowed reports whether a fix session follows blocking Review findings
// in round: the first MaxFixRounds rounds have one, the last does not (ADR
// 0040).
func FixAllowed(round int) bool { return round <= MaxFixRounds }
