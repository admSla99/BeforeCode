package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func newUsageCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "usage [id]",
		Short: "Show the tokens and the cost of the sessions bfc started in this clone",
		Long: `Show what the Claude Code sessions that bfc started in this clone used: the
tokens and the cost per plan and per role, the most expensive first. With a
plan, its sessions per role. With --json and a plan, each session too.

The cost is at the list prices of the API, as Claude Code reports it, also
when a subscription pays for it. The numbers come from
.git/beforecode/usage.jsonl, and those of sessions that have not ended from
usage-open beside it; both stay in this clone (ADR 0050). Sessions
that you open yourself are not in it.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var r usageReport
			s, err := openStore(cmd)
			if len(args) == 1 {
				s, err = openPlans(cmd, forReading)
			}
			if err != nil {
				return err
			}
			if len(args) == 1 {
				v, err := resolvePlan(cmd.Context(), s, args[0])
				if err != nil {
					return err
				}
				r.Plan = v.ShortID
			}
			lines, unreadable, err := usageLogOf(cmd.Context(), s).read()
			if err != nil {
				return err
			}
			r.sum(lines, unreadable)
			if asJSON {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(r)
			}
			return r.print(cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

// read returns the lines of the log, oldest first, then those of the sessions
// that have not ended, and how many could not be read. A clone without a log
// has none.
func (l usageLog) read() (lines []usageLine, unreadable int, err error) {
	if l == "" {
		return nil, 0, errors.New("the usage log of this clone was not found")
	}
	// The open sessions first: one that ends meanwhile is then in both, and
	// its line wins.
	var open []string
	files, _ := os.ReadDir(l.openSessions())
	for _, f := range files {
		if data, err := os.ReadFile(filepath.Join(l.openSessions(), f.Name())); err == nil {
			open = append(open, string(data))
		}
	}
	data, err := os.ReadFile(string(l))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, 0, fmt.Errorf("the usage log cannot be read: %w", err)
	}
	ended := map[string]bool{}
	for _, text := range append(strings.Split(string(data), "\n"), open...) {
		if strings.TrimSpace(text) == "" {
			continue
		}
		var u usageLine
		if json.Unmarshal([]byte(text), &u) != nil || u.Role == "" {
			unreadable++
			continue
		}
		if u.ID != "" && ended[u.ID] {
			continue
		}
		ended[u.ID] = true
		lines = append(lines, u)
	}
	return lines, unreadable, nil
}

// usageSum is what the sessions of one plan or one role used.
type usageSum struct {
	// Name is the Short ID, "" for the sessions of no plan, or the role.
	Name     string `json:"name"`
	Sessions int    `json:"sessions"`
	// NotReported are those of the Sessions that said nothing of their
	// usage, so that the sums are too low by them.
	NotReported int     `json:"not_reported"`
	Input       int64   `json:"input"`
	CacheRead   int64   `json:"cache_read"`
	CacheWrite  int64   `json:"cache_write"`
	Output      int64   `json:"output"`
	CostUSD     float64 `json:"cost_usd"`
}

func (s *usageSum) add(l usageLine) {
	s.Sessions++
	if !l.Reported {
		s.NotReported++
	}
	for _, m := range l.Models {
		s.Input += m.Input
		s.CacheRead += m.CacheRead
		s.CacheWrite += m.CacheWrite
		s.Output += m.Output
		s.CostUSD += m.CostUSD
	}
}

// usageReport is what bfc usage prints.
type usageReport struct {
	// Plan is the plan that was asked for; then Log has its sessions and
	// Plans is left out.
	Plan       string      `json:"plan,omitempty"`
	Plans      []usageSum  `json:"plans,omitzero"`
	Roles      []usageSum  `json:"roles"`
	Total      usageSum    `json:"total"`
	Log        []usageLine `json:"log,omitzero"`
	Unreadable int         `json:"unreadable_lines"`
}

func (r *usageReport) sum(lines []usageLine, unreadable int) {
	r.Unreadable, r.Total.Name = unreadable, "total"
	if r.Plan != "" {
		lines = slices.DeleteFunc(lines, func(l usageLine) bool { return l.Plan != r.Plan })
		r.Log = append([]usageLine{}, lines...)
	} else {
		r.Plans = usageBy(lines, func(l usageLine) string { return l.Plan })
	}
	r.Roles = usageBy(lines, func(l usageLine) string { return l.Role })
	for _, l := range lines {
		r.Total.add(l)
	}
}

// usageBy sums the lines per name, the most expensive first.
func usageBy(lines []usageLine, name func(usageLine) string) []usageSum {
	sums := []usageSum{}
	for _, l := range lines {
		i := slices.IndexFunc(sums, func(s usageSum) bool { return s.Name == name(l) })
		if i < 0 {
			i, sums = len(sums), append(sums, usageSum{Name: name(l)})
		}
		sums[i].add(l)
	}
	slices.SortStableFunc(sums, func(a, b usageSum) int { return cmp.Compare(b.CostUSD, a.CostUSD) })
	return sums
}

func (r usageReport) print(out io.Writer) error {
	if r.Total.Sessions == 0 {
		_, _ = fmt.Fprintln(out, "No session is logged yet"+r.of()+" in this clone.")
	} else {
		var text strings.Builder
		w := tabwriter.NewWriter(&text, 0, 0, 2, ' ', 0)
		row := func(s usageSum) {
			_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t$%.4f\n", cmp.Or(s.Name, "no plan"), s.Sessions, s.Input, s.CacheRead, s.CacheWrite, s.Output, s.CostUSD)
		}
		table := func(title string, sums []usageSum) {
			_, _ = fmt.Fprintf(w, "%s\tSESSIONS\tINPUT\tCACHE READ\tCACHE WRITE\tOUTPUT\tCOST\n", title)
			for _, s := range sums {
				row(s)
			}
		}
		if r.Plan == "" {
			table("PLAN", r.Plans)
			_, _ = fmt.Fprintln(w, "\t\t\t\t\t\t") // keeps the columns of both tables
		}
		table("ROLE", r.Roles)
		row(r.Total)
		if err := w.Flush(); err != nil {
			return err
		}
		for _, l := range strings.Split(strings.TrimSuffix(text.String(), "\n"), "\n") {
			_, _ = fmt.Fprintln(out, strings.TrimRight(l, " "))
		}
		_, _ = fmt.Fprintln(out, "\nThe cost is at API list prices, as Claude Code reports it.")
	}
	if n := r.Total.NotReported; n > 0 {
		_, _ = fmt.Fprintf(out, "%d %s reported nothing (stopped, or still running), so the sums are too low.\n", n, plural(n, "session"))
	}
	if r.Unreadable > 0 {
		_, _ = fmt.Fprintf(out, "%d %s of the log could not be read.\n", r.Unreadable, plural(r.Unreadable, "line"))
	}
	return nil
}

// of names the plan of the report in a sentence.
func (r usageReport) of() string {
	if r.Plan == "" {
		return ""
	}
	return " for " + r.Plan
}
