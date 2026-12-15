# demo.tape: the demo GIF of the README, docs/assets/demo.gif.
# record.sh runs it in the demo repository that setup.sh makes; run that, not this.
# The TUI opens on the Inbox, goes to the plan list, opens "Payments via Stripe",
# reads plan.md and intent.md, then the tasks tab and the Handoff of T-1.

Output "/src/docs/assets/demo.gif"

Set Shell "bash"
Set FontSize 16
Set Width 900
Set Height 600
Set Padding 16
Set WindowBar Colorful
# The logo's navy behind the TUI, as in the README and the social preview
# (ADR 0032); the TUI itself keeps the terminal's background.
Set Theme { "name": "BeforeCode", "background": "#000720", "foreground": "#d8deeb", "selection": "#1b2a4a", "cursor": "#22e5f5", "black": "#000720", "red": "#ff5c6c", "green": "#4be3a0", "yellow": "#f26a1b", "blue": "#5a8dff", "purple": "#b48cff", "cyan": "#22e5f5", "white": "#d8deeb", "brightBlack": "#7381a3", "brightRed": "#ff5c6c", "brightGreen": "#4be3a0", "brightYellow": "#f26a1b", "brightBlue": "#5a8dff", "brightPurple": "#b48cff", "brightCyan": "#22e5f5", "brightWhite": "#ffffff" }
Set Framerate 20
Set TypingSpeed 80ms
Env COLORTERM "truecolor"

Hide
Type "cd /tmp/demo/shop && clear" Enter
Sleep 500ms
Show

Sleep 500ms
Type "bfc" Sleep 400ms Enter
Wait+Screen /things need you/
Sleep 2.5s

# The plan list.
Tab
Wait+Screen /Payments via Stripe/
Sleep 2s

# Payments via Stripe, the in-progress plan: plan.md, then intent.md.
Down
Sleep 600ms
Down
Sleep 1s
Enter
Wait+Screen /## Context|Context/
Sleep 2s
Down 6
Sleep 1.5s
Tab
Sleep 2s

# The tasks tab and the Handoff of the completed T-1.
Tab
Wait+Screen /completed/
Sleep 2s
Down
Sleep 800ms
Up
Sleep 500ms
Enter
Wait+Screen /Stripe client and keys/
Sleep 3s
Escape
Sleep 1s

# Back to the list.
Escape
Wait+Screen /Search across orders/
Sleep 2s
Hide
Type "q"
