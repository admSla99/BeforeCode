# screenshots.tape: the screenshots of the README, docs/assets/screenshot-*.png.
# record.sh runs it in the demo repository that setup.sh makes; run that, not this.

Output "/tmp/screenshots.gif"

Set Shell "bash"
Set FontSize 16
Set Width 900
Set Height 600
Set Padding 16
Set WindowBar Colorful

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
