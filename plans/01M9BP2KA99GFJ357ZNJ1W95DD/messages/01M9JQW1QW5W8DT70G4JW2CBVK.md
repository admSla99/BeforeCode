---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T14:24:47Z
agent: claude-code
reply_to: 01M9JQVF66WP1VPT4N8YETPQNQ
---

Jednoducho: nie je to otázka, na ktorú musíš niečo rozhodnúť — je to len oznámenie, že sme sa trochu odchýlili od pôvodného plánu, aby si o tom vedel pri review.

O čo ide:
- Každý nadpis v plan.md dostane "kotvu" (anchor), napr. "## Moja sekcia" → #moja-sekcia. Správy v Diskusii odkazujú na časť plánu práve cez ňu (plan.md#<kotva>), takže bfc a Desktop app musia z rovnakého nadpisu vyrobiť presne rovnakú kotvu (AC-5).
- Kotvy v bfc robí Go funkcia core.Headings (internal/core/anchor.go). Pravidlo: malé písmená, medzera → "-", všetko okrem písmen, číslic, "-" a "_" sa vyhodí, opakovaný nadpis dostane "-1", "-2"…
- Zvyčajne by sa vo frontende použil hotový balík github-slugger. Ten ale vyhadzuje trochu iné znaky (niektoré symboly a Unicode znaky), takže pri nadpisoch s interpunkciou alebo diakritikou by kotva v appke mohla byť iná než v bfc — a odkaz zo správy by neviedol na správne miesto.
- Preto sme namiesto neho napísali vlastnú malú funkciu desktop/frontend/src/lib/slug.ts, ktorá je kópiou pravidla z core.Headings.
- Aby sa tie dve implementácie časom nerozišli, sú v súbore desktop/frontend/src/lib/anchors.fixture.json spoločné príklady (nadpis → očakávaná kotva). Kontroluje ich Go test (internal/core/anchor_desktop_test.go) aj frontend test (markdown.test.ts). Keď niekto zmení jednu stranu, test spadne.

Čo máš urobiť: nič. Ak ti táto voľba vyhovuje, stačí to nechať tak. Odpovedz len vtedy, ak by si predsa chcel github-slugger (neodporúčam, práve kvôli tým rozdielnym kotvám).
