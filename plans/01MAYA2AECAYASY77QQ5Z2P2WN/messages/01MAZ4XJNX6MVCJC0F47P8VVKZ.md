---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T20:19:24Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
options: ['Obnovia sa všetky plány, ktoré vtedy bežali alebo čakali v rade', 'Obnoví sa len plán zadaný v bfc run a plány čakajúce v rade, ostatné rozbehnuté spustíš ručne']
recommended: Obnovia sa všetky plány, ktoré vtedy bežali alebo čakali v rade
---

Keď runner skončí nečakane (počítač zaspí alebo proces spadne) a potom spustíš bfc run pre jeden plán: čo sa má stať s ostatnými plánmi, ktoré vtedy bežali? Plány zastavené cez bfc run stop ostávajú zastavené. Dnes by sa s ním obnovili len plány z radu, a pri paralelnom behu už rozbehnuté plány v rade nie sú.
