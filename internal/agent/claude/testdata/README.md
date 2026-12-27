# Recorded Claude Code output

The `*.jsonl` files are the standard output of a real Claude Code 2.1.328
(`claude --version`), recorded once on 2026-11-19 for issue #59 in an empty
git repository holding `notes.txt` with the word `hello`. The tests replay
them through `fakeclaude/`; no test starts the real Claude Code. `cmd/bfc`
builds the same fake for the TUI Grill (issue #66), and uses
`FAKECLAUDE_RESUME_*` to make only a resumed turn fail.

| File | Command | Exit |
| --- | --- | --- |
| `hello.jsonl` | `claude -p "Reply with exactly: hi" --output-format stream-json --verbose` | 0 |
| `tool.jsonl` | `claude -p "Read notes.txt with the Read tool and tell me its first word." --output-format stream-json --verbose --resume <session of hello.jsonl> --allowedTools Read` | 0 |
| `badresume.jsonl` | `claude -p "hi" --output-format stream-json --verbose --resume 00000000-0000-4000-8000-000000000000` | 1, with `badresume.stderr` on standard error |

Changes made after recording, so that the files hold nothing from the
recording machine:

- The `system`/`init` line keeps only `type`, `subtype`, `cwd`,
  `session_id`, `model`, `permissionMode`, `claude_code_version`, `uuid`
  and the built-in tools; the machine's plugins, skills, MCP servers and
  paths are removed.
- The recording directory is replaced by `/work`, also in the
  `partial_json` chunks of `tool.jsonl`.

The recording environment emits `stream_event` lines (partial messages) and
other line types such as `rate_limit_event`; the adapter reads only the
`type` of a line first and ignores the types it does not use, whatever their
other fields hold (issue #93: a `system` line in which a field the adapter
reads elsewhere had another type ended a turn as "not JSON").

What the recording showed about the command line of Claude Code 2.1.328:

- `-p` (`--print`) is a boolean flag; the prompt is a positional argument.
  `--allowedTools` takes several values, so the adapter ends the options
  with `--` and puts the prompt after it. This was checked with the real
  binary: `claude -p --output-format stream-json --verbose --allowedTools
  Read -- "--help: reply with exactly ok"` answered `ok`.
- `--output-format stream-json` needs `--verbose` with `-p`.
- Each line is one JSON object with a `type`. The adapter reads
  `assistant` (`message.content` blocks of type `text` and `tool_use`) and
  `result` (`result`, `is_error`, `errors`, `session_id`). Every line
  carries `session_id`; `--resume` with the session of the previous result
  continues it.
- A failed `--resume` prints a `result` line with `is_error: true` and the
  message in `errors`, writes the same message to standard error and exits 1.

## Usage

The `usage-*.jsonl` files are from Claude Code 2.1.356, recorded on
2026-12-23 for issue #301 in an empty git repository. They keep only the
answer and the `result` line, and of that line only the fields that say how
the turn ended and what it used.

| File | Command, beside `-p --output-format stream-json --verbose --model haiku` | Shows |
| --- | --- | --- |
| `usage-new.jsonl` | `--permission-mode plan` | two models in one turn: a helper and the one that answered |
| `usage-resumed.jsonl` | `--resume <session> --tools ""` | `modelUsage` and `total_cost_usd` are sums of the conversation, `model_usage_since_last_result` is the turn |
| `usage-failed.jsonl` | `--model no-such-model` | a failed turn reports its usage too |
| `usage-two-results.jsonl` | see "Words during a turn" | two turns in one process |

`usage-limit.jsonl` has the two `result` lines of a process with
`--max-budget-usd 0.0001`, cut in the same way, from Claude Code 2.1.358 on
2026-12-25 (issue #326). What it showed:

- The limit is looked at after a request to the model, so the last request
  goes over it. The result has `subtype: error_max_budget_usd` and the usage of
  the turn, and the process exits with 1.
- It counts one process, not the session: a resumed one starts from 0.
- With `--input-format stream-json` a message that comes after that gets a
  `result` of the same subtype at once, with an empty
  `model_usage_since_last_result`, and is never printed again with `isReplay`:
  it was not read.
- `--resume` with a higher limit goes on where the session stopped.

## The limits of the account

`hello.jsonl` and `tool.jsonl` each hold a `rate_limit_event` that allows.
Beside `status`, its `rate_limit_info` has
`resetsAt` in Unix seconds and `rateLimitType`, such as `five_hour`.

**A refusal was not seen.** That a refused turn prints the same event with
`status: rejected`, then a `result` with `is_error: true`, is an assumption;
to see it one has to use up a subscription. The tests write such turns by
hand (`limit_test.go`, `cmd/bfc/crewlimit_test.go`). Without the event a
refused turn is an error like any other.

## Words during a turn

Seen with Claude Code 2.1.356 on 2026-12-24 (issue #324), started with `-p
--input-format stream-json --output-format stream-json --replay-user-messages
--verbose`; `fakeclaude/words.go` behaves the same way:

- The input is one JSON object on a line: `{"type":"user","uuid":"<UUID>",
  "message":{"role":"user","content":[{"type":"text","text":"…"}]}}`. The
  prompt is the first one.
- Words written while a command runs are read when it ends, in the same turn.
  Claude Code then prints the `user` line again with `isReplay: true` and the
  same `uuid`. It does so for the prompt too.
- Words written after the last command get a second turn with a `result` of
  its own. `usage-two-results.jsonl` holds the two `result` lines, cut like
  the other `usage-*` files: `modelUsage` is the sum of the session,
  `model_usage_since_last_result` is the turn.
- `{"type":"control_request","request_id":"…","request":{"subtype":
  "interrupt"}}` ends the turn and its command within a second: a
  `control_response`, then a `result` with `is_error: true` and
  `model_usage_since_last_result`. With the input closed the process exits
  with 1. Words that were still unread start another turn first.
- The `result` of an interrupted turn comes before its command has ended: with
  the process killed 1 ms after the `result` the command went on, with 500 ms
  it had ended (Windows). The adapter waits a second.

## Written by hand

`review-pass.jsonl` is not a recording: it is the one `result` line of a
reviewer's turn (issue #231, ADR 0040) whose answer is a passing verdict, in
the shape the adapter reads from a real turn. The tests of `bfc review` write
the other answers they need as the same kind of line.
