---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T10:59:32Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
options: [Appka si vypýta plán bez pull requestov (nový prepínač bfc show); inak sa bfc show nemení, 'bfc show --json sa gh nepýta nikdy, takže merged_prs a counted_prs nedostanú ani agenti', 'Appka ukáže plán a potom si stav pull requestov dočíta druhým volaním, hoci ho dnes nikde nezobrazuje']
recommended: Appka si vypýta plán bez pull requestov (nový prepínač bfc show); inak sa bfc show nemení
---

Pri pláne in-progress čaká bfc show na gh kvôli merged_prs a counted_prs, ale Desktop appka tieto polia vôbec nepoužíva (kroky pull requestov berie z bfc work). Ako sa má čakaniu na GitHub vyhnúť?
