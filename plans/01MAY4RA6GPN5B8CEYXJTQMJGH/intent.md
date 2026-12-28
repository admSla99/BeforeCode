---
title: "Desktop app: a plan opens in under half a second"
labels: [desktop-app, cli]
---

## The ask

"preco otvaranie a loadovanie planov v bfc trva tak dlho je tam delay par sekund malo by to byt instatne. ak kliknem na nejaky plan v lavom bare tak trva to asi 3 sek kym sa otvori. zisti preco"

"ano to riesenie sa mi paci, vytvor plan na riesenie tohto problemu"

## Problem

A click on a plan in the left bar of the Desktop app takes about 3 seconds to open it; it should feel instant. The app runs `bfc show <id> --json`, which by reading the code (not measured) starts some 30 to 45 `git` processes: each directory of the plan is listed and read on its own, and the events three times. Starting a process is slow on Windows. A plan `in-progress` also waits for `gh` over the network.

## The fix the developer agreed to

- Read the plan's directory once: one `ls-tree -r` and one `cat-file --batch`, about 5 processes.
- Show the plan first and read the state of its pull requests afterwards.
- In the app, keep plans already opened, if still needed.

## How we know it worked

- A plan opens in under 0.5 s on the developer's Windows computer, measured before and after.
- What `bfc show` prints does not change, apart from what the late reading of pull requests needs.
