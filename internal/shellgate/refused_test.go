package shellgate_test

import (
	"slices"
	"testing"

	"github.com/admSla99/BeforeCode/internal/shellgate"
)

// refused are the commands of the table of ADR 0042, each with the group
// and the gate.allow entry that its refusal names.
var refused = []struct{ command, group, entry string }{
	{"curl https://example.com", shellgate.GroupNetwork, "curl"},
	{"curl.exe -s x", shellgate.GroupNetwork, "curl"},
	{"/usr/bin/curl x", shellgate.GroupNetwork, "curl"},
	{"CURL x", shellgate.GroupNetwork, "curl"},
	{"wget x", shellgate.GroupNetwork, "wget"},
	{"ssh host ls", shellgate.GroupNetwork, "ssh"},
	{"scp a host:b", shellgate.GroupNetwork, "scp"},
	{"sftp host", shellgate.GroupNetwork, "sftp"},
	{"rsync a host:b", shellgate.GroupNetwork, "rsync"},
	{"nc -l 80", shellgate.GroupNetwork, "nc"},
	{"git push", shellgate.GroupNetwork, "git push"},
	{"git push -u origin x", shellgate.GroupNetwork, "git push"},
	{"git -C sub push origin x", shellgate.GroupNetwork, "git push"},
	{"gh pr create --fill", shellgate.GroupNetwork, "gh pr create"},
	{"gh pr merge 4", shellgate.GroupNetwork, "gh pr merge"},
	{"gh pr -R o/r merge 4", shellgate.GroupNetwork, "gh pr merge"},
	{"gh api repos/o/r", shellgate.GroupNetwork, "gh api"},
	{"gh auth token", shellgate.GroupNetwork, "gh auth token"},
	{"gh pr comment 4 -b view", shellgate.GroupNetwork, "gh pr comment"},
	{"gh release upload v1 list", shellgate.GroupNetwork, "gh release upload"},
	{"sudo ls", shellgate.GroupMachine, "sudo"},
	{"powershell -c ls", shellgate.GroupMachine, "powershell"},
	{"pwsh -c ls", shellgate.GroupMachine, "pwsh"},
	{"cmd /c dir", shellgate.GroupMachine, "cmd"},
	{"reg add HKCU", shellgate.GroupMachine, "reg"},
	{"setx A b", shellgate.GroupMachine, "setx"},
	{"taskkill /IM node.exe", shellgate.GroupMachine, "taskkill"},
	{"pkill node", shellgate.GroupMachine, "pkill"},
	{"killall node", shellgate.GroupMachine, "killall"},
	{"git config --global user.name x", shellgate.GroupMachine, "git config --global"},
	{"git config set --system a.b x", shellgate.GroupMachine, "git config --system"},
	{"npm install -g x", shellgate.GroupMachine, "npm install -g"},
	{"npm i x --global", shellgate.GroupMachine, "npm install -g"},
	{"npm -g add x", shellgate.GroupMachine, "npm install -g"},
	{"git stash", shellgate.GroupShared, "git stash"},
	{"git stash pop", shellgate.GroupShared, "git stash"},
	{"GIT stash", shellgate.GroupShared, "git stash"},
	{"git stash push -m list", shellgate.GroupShared, "git stash"},
	{"git clean -fd", shellgate.GroupShared, "git clean"},
	{"git clean -fdx -enode_modules", shellgate.GroupShared, "git clean"},
	{"git gc", shellgate.GroupShared, "git gc"},
	{"git update-ref refs/heads/x HEAD", shellgate.GroupShared, "git update-ref"},
	{"git worktree remove x", shellgate.GroupShared, "git worktree"},
	{"git remote add x y", shellgate.GroupShared, "git remote"},
	{"git remote -v update", shellgate.GroupShared, "git remote"},
	{"git branch x", shellgate.GroupShared, "git branch"},
	{"git branch -v x", shellgate.GroupShared, "git branch"},
	{"git branch -D x", shellgate.GroupShared, "git branch"},
	{"git branch -avD x", shellgate.GroupShared, "git branch"},
	{"git branch -av x", shellgate.GroupShared, "git branch"},
	{"git branch --sort committerdate x", shellgate.GroupShared, "git branch"},
	{"git branch -f --list x", shellgate.GroupShared, "git branch"},
	{"git branch --set-upstream-to=origin/x", shellgate.GroupShared, "git branch"},
	{"npm publish", shellgate.GroupPublish, "npm publish"},
	{"npm --prefix web publish", shellgate.GroupPublish, "npm publish"},
	{"cargo publish", shellgate.GroupPublish, "cargo publish"},
	{"cargo +nightly publish", shellgate.GroupPublish, "cargo publish"},
	{"docker push x", shellgate.GroupPublish, "docker push"},
}

// bfc-mab5 AC-2: a command of the table is refused alone, joined with
// others, in a loop, behind env and NAME=value, in bash -c and in bfc
// evidence run, and the refusal names its group and its gate.allow entry.
func TestRefusedNamesTheGroupAndTheEntryOfTheTable(t *testing.T) {
	t.Parallel()
	for _, c := range refused {
		for _, form := range []string{
			c.command,
			"ls && " + c.command,
			"ls; " + c.command + " | cat",
			"ls\n" + c.command,
			"(" + c.command + ")",
			"for i in 1 2; do " + c.command + "; done",
			"if ! " + c.command + "; then ls; fi",
			"for i in 1 2; do bfc evidence run -- " + c.command + "; done",
			"if A=b bash -c '" + c.command + "'; then ls; fi",
			"env A=b " + c.command,
			"A=b " + c.command,
			"bash -c '" + c.command + "'",
			"bfc evidence run -- " + c.command,
			"bfc evidence run " + c.command,
			"bfc evidence run --other -- " + c.command,
			"bfc evidence run -- bfc evidence run -- " + c.command,
			"bfc evidence run --task T-1 --rejects -- " + c.command,
		} {
			r := shellgate.Refused(shellgate.Parse(form), nil)
			if r == nil || r.Group != c.group || r.Entry != c.entry || r.Command == "" {
				t.Errorf("%q: refusal = %+v, want %q and the entry %q", form, r, c.group, c.entry)
			}
		}
	}
}

// bfc-mab5 AC-3: everything else runs, among it the forms of git and gh that
// only show or list, and a word of the table that is no command.
func TestRefusedLeavesEverythingElseAlone(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		"", "ls -la", "rm -rf build", "go test ./... > out.txt", "python -c 'print(1)'", "npm install", "npm ci", "npm ls -g",
		"npm run build -- -g", "cargo build", "docker build .", "make publish", "npm run publish",
		"git status", "git commit -m 'git push; curl x'", "git fetch origin", "git merge x", "git checkout -- a", "git reset --hard",
		"git branch", "git branch -a", "git branch -vv", "git branch -av", "git branch -avv", "git branch -ra", "git branch -rv", "git branch -lr 'x*'", "git branch --show-current", "git branch --list 'x*'",
		"git branch -r --contains HEAD", "git branch --merged main", "git branch --sort=-committerdate",
		"git branch -a --sort -committerdate", "git branch --sort committerdate", "git branch --format '%(refname:short)'", "git branch -v --abbrev=12", "git branch -v --no-abbrev",
		"git remote", "git remote -v", "git remote show origin", "git remote get-url origin",
		"git stash list", "git stash show -p", "git worktree list", "git clean -n", "git clean -nd", "git clean --dry-run",
		"git config user.name", "git config user.name x",
		"gh pr view 4", "gh pr -R o/r view 4", "gh pr list --json number", "gh run view 5", "gh pr checks 4", "gh pr diff 4",
		"gh auth status", "gh status", "gh pr status", "gh pr create --help", "gh --version", "gh",
		"echo curl", "grep -r curl .", "ls curl", "which ssh", "cat cmd/bfc/main.go", "curlew x", "bfc push", "bfc show ssh",
	} {
		if r := shellgate.Refused(shellgate.Parse(command), nil); r != nil {
			t.Errorf("%q is refused: %+v", command, r)
		}
	}
}

// bfc-mab5 AC-6: an entry of gate.allow permits what it names, word by word:
// the entry that the refusal names, a shorter one, or the start of the
// command as written. It permits nothing beside it.
func TestRefusedKeepsTheExceptionsOfGateAllow(t *testing.T) {
	t.Parallel()
	for _, c := range refused {
		if r := shellgate.Refused(shellgate.Parse(c.command), []string{c.entry}); r != nil {
			t.Errorf("%q with the entry %q is refused: %+v", c.command, c.entry, r)
		}
	}
	for _, c := range []struct {
		command, entry string
		want           bool
	}{
		{"git stash pop", "git", true},
		{"curl http://localhost:8080/x", "curl http://localhost:8080/x", true},
		{"curl http://localhost:8080/x -d a", "curl http://localhost:8080/x", true},
		{"curl http://example.com", "curl http://localhost:8080/x", false},
		{"git stash; curl x", "git stash", false},
		{"git stash", "git stas", false},
		{"gh pr merge 4", "gh pr create", false},
		{"npm publish", "npm install -g", false},
		{"curl x", "", false},
	} {
		if r := shellgate.Refused(shellgate.Parse(c.command), []string{c.entry}); (r == nil) != c.want {
			t.Errorf("%q with the entry %q: refusal = %+v, want permitted = %t", c.command, c.entry, r, c.want)
		}
	}
}

// bfc-zb1v AC-1, AC-2: rtk runs the command behind it, so a refusal and an
// entry of gate.allow are for that command.
func TestRefusedJudgesTheCommandBehindRtk(t *testing.T) {
	t.Parallel()
	for _, c := range refused {
		for _, form := range []string{"rtk " + c.command, "rtk proxy " + c.command, "rtk err " + c.command} {
			l := shellgate.Parse(form)
			if r := shellgate.Refused(l, nil); r == nil || r.Group != c.group || r.Entry != c.entry {
				t.Errorf("%q: refusal = %+v, want %q with the entry %q", form, r, c.group, c.entry)
			}
			if r := shellgate.Refused(l, []string{c.entry}); r != nil {
				t.Errorf("%q: the entry %q does not permit it: %+v", form, c.entry, r)
			}
		}
	}
	for _, command := range []string{
		"rtk", "rtk --version", "rtk gain", "rtk gain --history", "rtk proxy", "rtk run", "rtk init -g",
		"rtk git status", "rtk go test ./...", "rtk read a.txt --max-lines 5", "rtk err go test ./...", "rtk grep curl a.txt",
	} {
		if r := shellgate.Refused(shellgate.Parse(command), nil); r != nil {
			t.Errorf("%q refused: %+v", command, r)
		}
	}
}

// bfc-zb1v AC-3: only what surely is one plain command counts as the command
// behind rtk for a list of commands. Everything else stays what it is.
func TestBehindRtkIsOnlyAPlainCommand(t *testing.T) {
	t.Parallel()
	for command, want := range map[string][]string{
		"git log":                       {"git", "log"},
		"rtk git log -3":                {"git", "log", "-3"},
		"rtk -v --skip-env git log":     {"git", "log"},
		"rtk proxy git log":             {"git", "log"},
		"rtk proxy -- git log":          {"git", "log"},
		"rtk rtk proxy git log":         {"git", "log"},
		"rtk read a.txt --max-lines 5":  {"head", "a.txt", "--max-lines", "5"},
		"rtk gain":                      {"gain"},
		"rtk":                           {"rtk"},
		"rtk proxy":                     {"rtk", "proxy"},
		"rtk proxy 'git log'":           {"rtk", "proxy", "git log"},
		"rtk run -c 'git log'":          {"rtk", "run", "-c", "git log"},
		"rtk err git log":               {"rtk", "err", "git", "log"},
		"rtk run -c":                    {"rtk", "run", "-c"},
		"rtk run -c ''":                 {"rtk", "run", "-c", ""},
		"rtk err ''":                    {"rtk", "err", ""},
		"rtk proxy ''":                  {"rtk", "proxy", ""},
		"./rtk git log":                 {"./rtk", "git", "log"},
		"rtk.exe git log":               {"rtk.exe", "git", "log"},
		"bfc evidence run -- rtk git x": {"bfc", "evidence", "run", "--", "rtk", "git", "x"},
	} {
		if got := shellgate.Parse(command).Parts[0].BehindRtk(); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", command, got, want)
		}
	}
}
