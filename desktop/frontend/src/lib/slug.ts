// The anchors of headings, by the rule of core.Headings
// (internal/core/anchor.go): lower case, a space becomes "-", everything
// but letters, digits, "-" and "_" is dropped, and a repeated anchor gets
// "-1", "-2", …. Messages point at plan.md#<anchor>, so the Desktop app
// must give each heading exactly the anchor bfc gives it.

/** slug is the anchor of a heading text before repeats are numbered. */
export function slug(text: string): string {
  let out = "";
  for (const ch of text.toLowerCase()) {
    if (ch === " ") out += "-";
    else if (ch === "-" || ch === "_" || /[\p{L}\p{N}]/u.test(ch)) out += ch;
  }
  return out;
}

/** Slugger numbers repeated anchors within one document. */
export class Slugger {
  private used = new Map<string, number>();

  slug(text: string): string {
    const base = slug(text);
    const n = this.used.get(base);
    if (n === undefined) {
      this.used.set(base, 1);
      return base;
    }
    this.used.set(base, n + 1);
    return `${base}-${n}`;
  }
}
