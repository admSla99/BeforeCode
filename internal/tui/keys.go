package tui

import "charm.land/bubbles/v2/key"

// listKeys are the keys of the plan list. Every screen keeps its keys in one
// such map; the help line is generated from it.
type listKeys struct {
	Up, Down, Open, Search, ClearSearch, StateFilter, New, Inbox, Quit key.Binding
}

func newListKeys() listKeys {
	return listKeys{
		Up:          key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:        key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Open:        key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		Search:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		ClearSearch: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear search")),
		StateFilter: key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "state")),
		New:         key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
		Inbox:       key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "inbox")),
		Quit:        key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// ShortHelp lists the keys shown in the help line.
func (k listKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Open, k.Search, k.StateFilter, k.New, k.Inbox, k.Quit}
}

// FullHelp is the same as ShortHelp; the list has no long help.
func (k listKeys) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

// inboxKeys are the keys of the Inbox. Tab switches to the plan list, as
// the same key in the plan list switches back. Claim is enabled on a
// claimable line, Acknowledge on a Finding line, HideHint while the footer
// hint is shown. Confirm and Cancel answer the reason line of Acknowledge.
type inboxKeys struct {
	Up, Down, Open, OpenPlan, Back, Claim, Acknowledge, HideHint, Plans, Quit key.Binding
	Retry                                                                     key.Binding
	Confirm, Cancel                                                           key.Binding
}

func newInboxKeys() inboxKeys {
	return inboxKeys{
		Up:   key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down: key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Open: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		// OpenPlan and Back are the keys of the summary of a Merge item,
		// where enter opens the plan and esc returns to the Inbox.
		OpenPlan: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open plan")),
		Back:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Retry:    key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "retry")),
		Claim:    key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "claim")),
		// k is up and a approves on the detail, so acknowledge is K.
		Acknowledge: key.NewBinding(key.WithKeys("K"), key.WithHelp("K", "acknowledge")),
		Confirm:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "acknowledge")),
		Cancel:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		HideHint:    key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "hide")),
		Plans:       key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "plans")),
		Quit:        key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// ShortHelp lists the keys shown in the help line.
func (k inboxKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Open, k.Retry, k.Claim, k.Acknowledge, k.HideHint, k.Plans, k.Quit}
}

// FullHelp is the same as ShortHelp.
func (k inboxKeys) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

// detailKeys are the keys of the plan detail. The review keys are shown and
// accepted only when the plan allows the action for the current user.
type detailKeys struct {
	SwitchDoc, Edit, Grill, Scroll, Back, Quit key.Binding
	// Up and Down select a Task on the tasks tab and a Message on the
	// discussion tab.
	Up, Down, Handoffs                  key.Binding
	RunLog, StopRun, ConfirmStop, Retry key.Binding
	// Reply and NewMessage write on the discussion tab; Choose and Cancel
	// work the ref picker and the lines typed there.
	Reply, NewMessage, Choose, Cancel key.Binding
	// CopyPrompt and Implement start an agent on the Tasks from the tasks
	// tab; Start confirms the run (ADR 0020).
	CopyPrompt, Implement, Start key.Binding
	// AskAI starts the AI's turn on an open Question to ai in the
	// discussion; StopTurn stops it, and after a turn without an answer
	// AskAgain starts it again and Dismiss forgets it.
	AskAI, StopTurn, AskAgain, Dismiss key.Binding
	// Check starts the plan check of the pull requests that lack a valid
	// one (ADR 0035).
	Check key.Binding
	// Acknowledge asks for the reason to acknowledge the selected check
	// on the checks tab.
	Acknowledge key.Binding
	Review      map[ReviewAction]key.Binding
}

func newDetailKeys() detailKeys {
	return detailKeys{
		SwitchDoc:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch")),
		Up:          key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑↓", "select")),
		Down:        key.NewBinding(key.WithKeys("down", "j")),
		Retry:       key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "retry")),
		RunLog:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "run log")),
		StopRun:     key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "stop run")),
		ConfirmStop: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "stop run")),
		Handoffs:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "handoffs")),
		// q and r are quit and request changes on the detail, so the
		// discussion replies with enter and writes a new Message with n.
		Reply:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "reply")),
		NewMessage: key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
		Choose:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "choose")),
		Cancel:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		CopyPrompt: key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "copy prompt")),
		Implement:  key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "implement")),
		Start:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "start")),
		AskAI:      key.NewBinding(key.WithKeys("A"), key.WithHelp("A", "ask ai")),
		StopTurn:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "stop ai")),
		AskAgain:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "ask ai again")),
		Dismiss:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "dismiss")),
		// k is up on the tasks and discussion tabs, so the check is v.
		Check: key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "check PR")),
		// k is up and a approves, so acknowledge is K, as in the Inbox.
		Acknowledge: key.NewBinding(key.WithKeys("K"), key.WithHelp("K", "acknowledge")),
		Edit:        key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		Grill:       key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "grill")),
		// The viewport handles scrolling; this binding only shows in help.
		Scroll: key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑↓", "scroll")),
		Back:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		Review: map[ReviewAction]key.Binding{
			ActionSubmit:         key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "submit")),
			ActionApprove:        key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "approve")),
			ActionRequestChanges: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "changes")),
			ActionClose:          key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "close")),
			ActionDone:           key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "done")),
		},
	}
}

// grillKeys are the keys of the Grill. Enter has one binding with several
// help texts, one for each state. While an answer is typed, letters are
// text, so finishing takes ctrl+f there.
type grillKeys struct {
	Send, Start, Continue, Retry, SendAnswer key.Binding
	Finish, FinishTyping, Write              key.Binding
	Cancel, CancelTurn, Quit                 key.Binding
	// Up and Down select an option; BackToOptions leaves the answer line
	// for the option list.
	Up, Down, BackToOptions key.Binding
	// Skip skips the open Question from the answer line; ConfirmSkip and
	// Back answer the finish confirmation (ADR 0019).
	Skip, ConfirmSkip, Back key.Binding
}

func newGrillKeys() grillKeys {
	return grillKeys{
		Send:          key.NewBinding(key.WithKeys("enter")),
		Start:         key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "start the Grill")),
		Continue:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "continue")),
		Retry:         key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "retry")),
		SendAnswer:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "send answer")),
		Finish:        key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "finish")),
		FinishTyping:  key.NewBinding(key.WithKeys("ctrl+f"), key.WithHelp("ctrl+f", "finish")),
		Write:         key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "write plan.md")),
		Cancel:        key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		CancelTurn:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel turn")),
		Quit:          key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
		Up:            key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑↓", "select")),
		Down:          key.NewBinding(key.WithKeys("down", "j")),
		BackToOptions: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "options")),
		Skip:          key.NewBinding(key.WithKeys("ctrl+x"), key.WithHelp("ctrl+x", "skip")),
		ConfirmSkip:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "skip them and finish")),
		Back:          key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
	}
}
