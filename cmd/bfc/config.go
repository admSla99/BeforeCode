package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/config"
)

func newConfigCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show the settings of the roles, and change your own",
		Long: `Show what the Claude Code sessions that bfc starts begin with, per role, and
where each setting comes from (ADR 0051):

  built in  the defaults of bfc
  team      the section roles of .beforecode/config.yaml on the default branch;
            change it through a pull request
  personal  .git/beforecode/config.yaml of this clone, which is never committed
            and counts for firstmate, grill, write-plan, thread and crewmate

The last one that has a key wins, with its whole value. bfc config set and
bfc config unset change the personal file.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return showConfig(cmd, asJSON) },
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	cmd.AddCommand(&cobra.Command{
		Use:   "set <role>.<key> <value>",
		Short: "Change one of your own settings in this clone",
		Long: `Change one of your own settings in .git/beforecode/config.yaml. It counts from
the next session, in this checkout and in every worktree of the clone.

  bfc config set firstmate.skills off
  bfc config set firstmate.commands "go test, go vet"
  bfc config set grill.effort xhigh
  bfc config set thread.tools []
  bfc config set crewmate.max_cost 5
  bfc config set crewmate.auto_resume on

A list has commas between its entries, or is written as in YAML; it replaces
the team's list, and [] takes away what the team added. max_cost is what each
crewmate may cost, in dollars; without it there is no limit. With auto_resume
on, the work that waits at the limit of the Claude subscription goes on by
itself, also what waits already; without it bfc crew resume starts it.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := editConfig(cmd, args[0], func(data []byte, role, key string) ([]byte, error) {
				return config.SetPersonal(data, role, key, args[1])
			}); err != nil {
				return err
			}
			if args[0] == config.CrewmateRole+"."+config.KeyAutoResume && strings.TrimSpace(args[1]) == config.On {
				return turnOnAutoResume(cmd)
			}
			return nil
		},
	}, &cobra.Command{
		Use:   "unset <role>.<key>",
		Short: "Remove one of your own settings in this clone",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return editConfig(cmd, args[0], config.UnsetPersonal)
		},
	})
	return cmd
}

// byPerson reports whether a person runs the command, not an agent: each mark
// of a session is enough, because one that bfc started may lose one of them.
func byPerson(cmd *cobra.Command) bool {
	mark, _ := lookupEnv(cmd, runEnv)
	started, _ := lookupEnv(cmd, claude.StartedEnv)
	return insideAgent(cmd) == "" && mark == "" && started == ""
}

// editConfig changes the developer's own file. Only a person may: a First mate
// that could would give itself more commands.
func editConfig(cmd *cobra.Command, name string, edit func(data []byte, role, key string) ([]byte, error)) error {
	if !byPerson(cmd) {
		return fmt.Errorf("bfc config %s is for people and refuses to run inside an agent; run it in your own terminal", cmd.Name())
	}
	i := strings.LastIndex(name, ".")
	if i < 1 {
		return fmt.Errorf("%q names no setting; write <role>.<key>, such as firstmate.skills", name)
	}
	s, err := openStore(cmd)
	if err != nil {
		return err
	}
	path, err := personalConfig(cmd.Context(), s)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if data, err = edit(data, name[:i], name[i+1:]); err != nil {
		return err
	}
	if len(data) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return replaceFile(path, data)
}

// replaceFile writes a file whole or not at all: a session may read it at any
// moment.
func replaceFile(path string, data []byte) (err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	if _, err := f.Write(data); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// roleJSON is one role of bfc config --json.
type roleJSON struct {
	Role string `json:"role"`
	// Personal says that a developer may have their own settings of it.
	Personal bool `json:"personal"`
	// Offered are the built-in tools it always has; the setting tools adds to
	// them.
	Offered []string `json:"offered_tools"`
	// Settings are the keys of the section roles.
	Settings map[string]settingJSON `json:"settings"`
}

type settingJSON struct {
	// Value is a word, such as project, a list, or for max_cost a number, null
	// without one.
	Value any   `json:"value"`
	From  layer `json:"from"`
}

func showConfig(cmd *cobra.Command, asJSON bool) error {
	ctx := cmd.Context()
	s, err := openStore(cmd)
	if err != nil {
		return err
	}
	team, err := teamRoles(ctx, s)
	if err != nil {
		return err
	}
	personal, err := personalRoles(ctx, s)
	if err != nil {
		return err
	}
	var all []roleJSON
	for _, name := range config.RoleNames() {
		r, err := settingsOf(name, team, personal)
		if err != nil {
			return err
		}
		out := roleJSON{Role: name, Personal: config.PersonalRole(name), Offered: append([]string{}, r.offered...), Settings: map[string]settingJSON{}}
		for _, key := range config.KeysOf(name) {
			out.Settings[key] = settingJSON{r.Value(key), r.from[key]}
		}
		all = append(all, out)
	}
	if asJSON {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(struct {
			Roles []roleJSON `json:"roles"`
		}{all})
	}
	return printConfig(cmd.OutOrStdout(), all)
}

func printConfig(out io.Writer, all []roleJSON) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "ROLE\tSETTING\tVALUE\tFROM")
	for _, r := range all {
		name := r.Role
		for _, key := range config.KeysOf(r.Role) {
			set := r.Settings[key]
			value, _ := set.Value.(string)
			if key == config.KeyMaxCost {
				value = "no limit"
				if d, ok := set.Value.(float64); ok {
					value = dollars(d)
				}
			}
			if list, ok := set.Value.([]string); ok {
				value = strings.Join(list, ", ")
				switch {
				case key == config.KeyTools:
					value = strings.Join(append(append([]string{}, r.Offered...), list...), ", ")
				case key == config.KeyCommands && len(list) > 0:
					value = "its own, " + value
				case key == config.KeyCommands:
					value = "its own"
				}
				if value == "" {
					value = "none"
				}
			}
			_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, key, value, set.From)
			name = ""
		}
	}
	return w.Flush()
}
