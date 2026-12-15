# screenshots.tape: the screenshots of the README, docs/assets/screenshot-*.png.
# record.sh runs it in the demo repository that setup.sh makes; run that, not this.

Output "/tmp/screenshots.gif"

Set Shell "bash"
Set FontSize 16
Set Width 900
Set Height 600
Set Padding 16
Set WindowBar Colorful
# The logo's navy behind the TUI, as in the README and the social preview
# (ADR 0032); the TUI itself keeps the terminal's background.
Set Theme { "name": "BeforeCode", "background": "#000720", "foreground": "#d8deeb", "selection": "#1b2a4a", "cursor": "#22e5f5", "black": "#000720", "red": "#ff5c6c", "green": "#4be3a0", "yellow": "#f26a1b", "blue": "#5a8dff", "purple": "#b48cff", "cyan": "#22e5f5", "white": "#d8deeb", "brightBlack": "#7381a3", "brightRed": "#ff5c6c", "brightGreen": "#4be3a0", "brightYellow": "#f26a1b", "brightBlue": "#5a8dff", "brightPurple": "#b48cff", "brightCyan": "#22e5f5", "brightWhite": "#ffffff" }
Env COLORTERM "truecolor"

Hide
Type "cd /tmp/demo/shop && clear && bfc" Enter
Wait+Screen /things need you/
Sleep 1s
Show
Screenshot "/src/docs/assets/screenshot-inbox.png"

Hide
Tab
Wait+Screen /Search across orders/
Sleep 1s
Show
Screenshot "/src/docs/assets/screenshot-plans.png"

# Payments via Stripe, the in-progress plan: plan.md and the tasks tab.
Hide
Down 2
Enter
Wait+Screen /Context/
Sleep 1s
Show
Screenshot "/src/docs/assets/screenshot-plan.png"

Hide
Tab
Tab
Wait+Screen /completed/
Sleep 1s
Show
Screenshot "/src/docs/assets/screenshot-tasks.png"

# Dark mode for the shop, a draft in its Grill: the Grill screen.
Hide
Escape
Wait+Screen /Search across orders/
Up 5
Down 3
Enter
Wait+Screen /g opens the Grill/
Type "g"
Wait+Screen /recommended/
Sleep 1s
Show
Screenshot "/src/docs/assets/screenshot-grill.png"

Hide
Type "q"
