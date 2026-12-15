# Demo recording

The demo GIF and the screenshots of the README are recorded from the real `bfc` with [VHS](https://github.com/charmbracelet/vhs). Regenerate them after a change to the TUI, from the repository root:

```
scripts/demo/record.sh
```

It needs Docker and Go, nothing else: VHS, its browser and git run in a container, so the result is the same on Linux, macOS and Windows (in Git Bash). It takes about a minute and writes:

- `docs/assets/demo.gif`: the TUI from the Inbox to the plan list, the plan detail of an in-progress plan, its tasks tab and a Handoff.
- `docs/assets/screenshot-inbox.png`, `screenshot-plans.png`, `screenshot-plan.png`, `screenshot-tasks.png` and `screenshot-grill.png`.

Look at them before you commit: a GIF that stops early means a `Wait` in a tape timed out, and `record.sh` prints the screen it saw.

## How it works

- `record.sh` builds `bfc` for Linux from this checkout, builds the image of `Dockerfile` (the VHS image with git), and runs the rest inside it.
- `setup.sh <dir>` makes the demo repository: a bare repository as the remote and a clone of a fictional shop with five plans, one in each state (draft, draft in its Grill, in review, approved, in progress with a completed and a claimed Task). Its people are made up: Jana (`jana@example.com`), who runs the TUI, and Tom (`tom@example.com`). `approval.required_approvals` is 0, so Jana approves her own plans.
- Each `*.tape` drives the TUI in that repository. `demo.tape` writes the GIF and `screenshots.tape` the PNGs. A new tape is picked up on its own.

The terminal is 900x600 pixels at font size 16, a little larger than 80x24. Both tapes set a VHS theme whose background is the logo's navy (#000720) and `COLORTERM=truecolor`, so the recording shows the TUI's dark theme in true color on the background of the README and the social preview (ADR 0032). Keep the GIF under 5 MB and about 30 seconds.
