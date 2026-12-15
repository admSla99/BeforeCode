## Context

The Desktop app (ADR 0027) syncs every 15 s only while its window is focused (`syncLoop` in `desktop/internal/service/sync.go`, `SetFocused`), and it has no notifications. A developer who lets agents work learns about a review, a Question, a Finding or a finished Task only by looking.

What waits on the user comes from `bfc inbox --json`: `identity`, `findings` (plan, PR, check ULID, criterion or out of scope), `reviews` and `questions` (ULID, author, body), computed by `core.WaitingOn`. The Tasks of every plan, with state, holder and agent, come from `bfc list --json` (`tasks`, `author`). The Desktop app must not compute these rules itself (ADR 0027 decision 4).

Agents write as the git author of the clone, so "written by the user" cannot tell the user's own clicks from their agents' work: only the app's own writes are left out.

This plan builds on plan bfc-n5et (`bfc tip --json` and the app's watch loop): a write by an agent in a terminal does not show in a sync, only in the tip. Implement bfc-n5et first.

Wails v3.1.0 has a notifications service (`github.com/wailsapp/wails/v3/pkg/services/notifications`): `RequestNotificationAuthorization`, `SendNotification` with `Data`, and `OnNotificationResponse` for a click. Its documentation says macOS needs a properly bundled and signed app; the Desktop release is not signed (ADR 0029), so on macOS notifications may be refused.

Assumed, not yet grilled: notifications are on by default; they are sent only while the window is not focused (the Inbox shows the same while it is); the background intervals are 60 s for sync and 10 s for the tip.

## Approach

- Snapshot and news (service, pure code): a snapshot of the open repository is a set of keys built from `bfc inbox --json` and `bfc list --json`: `review <short_id>`, `question <ULID>`, `finding <check ULID> <pr> <criterion or out of scope>`, and for each Task of a plan whose author is `identity`, `task <short_id> <T-n> <state>` for the states completed and Paused. `news(before, after)` returns a Notice for every key in `after` that is not in `before`, with the plan's Short ID and a text: "Review: <title>", "Question from <name>: <first line>", "Finding on PR #<n>: <not met: AC-n | out of scope: …>", "<T-n> completed by <holder>: <task text>" or "<T-n> Paused by <holder>".
- When: the first snapshot after `OpenRepository` is the baseline and notifies nothing. A new snapshot is taken after a sync that brought changes and after a moved tip (bfc-n5et). After the app's own write the snapshot is taken without notifying. While the window is focused the snapshot only replaces the baseline; while it is not, the news are sent, then it replaces the baseline. More than three Notices in one snapshot are sent as one: "<n> new items in BeforeCode".
- Background: while the window is not focused, the sync loop syncs every `BackgroundSyncInterval` (60 s) and the watch loop of bfc-n5et reads the tip every `BackgroundWatchInterval` (10 s); focused intervals do not change.
- Notifier: the service gets a small `notifier` interface (`Authorize() (bool, error)`, `Send(Notice) error`), faked in tests. `main.go` implements it with the Wails notifications service; `Data` carries the repository and Short ID. A click shows and focuses the window and emits `"open-plan"`; `App.svelte` opens that plan when the repository is the open one.
- Setting: `settings.json` gets `notifications` (missing means on). The service has `Notifications()` returning `{enabled, available, error}` and `SetNotifications(bool)`. The header gets a bell toggle; when authorization fails, it shows "Notifications are not available: <error>" and the app keeps working.

## Affected areas

- `desktop/internal/service`: a new `notify.go` with tests, `sync.go` (background interval), the watch loop of bfc-n5et, `service.go` (settings).
- `desktop/internal/bfccli/testdata/fakebfc`: changing answers of `inbox --json` and `list --json` between calls.
- `desktop/main.go`: the notifications service, the click handler, the `"open-plan"` event.
- `desktop/frontend/src/App.svelte` and a new bell toggle component with its test.
- `desktop/README.md` (notifications, macOS limit) and the Desktop app's description in `docs/design.md`.

## Out of scope

- Email, Slack or any notification outside this machine.
- A tray icon, running with the window closed, starting with the system.
- Changes to `bfc` or the TUI.
- Signing the macOS app.

## Tasks

- T-1: Build the snapshot from `bfc inbox --json` and `bfc list --json` and `news(before, after)` with the Notice texts and the summary of more than three, with table tests.
- T-2: Sync every 60 s and read the tip every 10 s while the window is not focused, with tests of both loops.
- T-3: Wire the snapshots to the notifier (baseline at open, own writes silent, send only while unfocused), with tests against the fake notifier and the fake bfc.
- T-4: Implement the notifier with the Wails notifications service in `main.go`, open the plan on a click through `"open-plan"`, add the `notifications` setting and the bell toggle with the unavailable reason, and update `desktop/README.md` and `docs/design.md`.

## Acceptance criteria

- AC-1: With the window not focused, a new review the user may approve, a new Question addressed to them, a new Finding on their plan, or a Task of their plan becoming completed or Paused produces one system notification each, with the Short ID and the text of the Approach.
- AC-2: Nothing is notified for what was there when the repository was opened, for the app's own writes, or while the window is focused; an item seen while focused is not notified later.
- AC-3: A Task completed by the user's agent in a terminal of the same clone is notified within 15 seconds with the window not focused, without a push.
- AC-4: More than three new items in one snapshot produce one notification "<n> new items in BeforeCode".
- AC-5: Clicking a notification shows and focuses the window on its plan.
- AC-6: Turning notifications off in the header stops them and is kept after a restart; with no setting stored they are on.
- AC-7: When the system refuses notifications, the header says "Notifications are not available" with the reason and everything else works.
- AC-8: With the window not focused the app syncs every 60 s and reads the tip every 10 s; focused it keeps 15 s and 2 s.
