---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:33:27Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#out-of-scope
options: ['Áno, ponechať', 'Nie, vrátiť']
recommended: Áno, ponechať
---

Odchýlka od plánu: plán hovorí, že prvé pravidlo (vždy zakázané) sa nemení. Zmenil som, že ho kontrola uplatní aj na príkaz v cykle, podmienke alebo zátvorke, napr. 'if ...; then git push --force; fi'. Doteraz také riadky posudzoval model; bez neho by prešli, a to by porušilo AC-6. Súhlasíš?
