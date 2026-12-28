---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T14:33:58Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
options: ['Nič navyše: oba plány bežia a konflikt sa rieši na druhom pull requeste', 'Pri pláne sa dá povedať, že počká na dokončenie iného plánu', 'Runner sám podrží plán, ktorý by menil rovnaké súbory ako bežiaci plán']
recommended: 'Nič navyše: oba plány bežia a konflikt sa rieši na druhom pull requeste'
---

Dva plány môžu meniť tie isté súbory. Nová plan branch vzniká z HEAD tvojho checkoutu, takže druhý plán nevidí nezmergované zmeny prvého a konflikt sa ukáže až na pull requeste. Čo s tým má tento plán robiť?
