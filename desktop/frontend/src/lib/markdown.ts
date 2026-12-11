import { Marked, type Tokens } from "marked";
import DOMPurify from "dompurify";
import { Slugger } from "./slug";

/** A heading of a rendered document, for the outline. */
export interface Heading {
  level: number;
  text: string;
  id: string;
}

export interface Rendered {
  html: string;
  headings: Heading[];
}

const escapes: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };
function escape(s: string): string {
  return s.replace(/[&<>"']/g, (c) => escapes[c]);
}

// An ATX heading ("## Title"); core.Headings knows no other kind.
const atx = /^ {0,3}#{1,6}(\s|$)/;
const criterion = /^(AC-[1-9][0-9]*):?\s*/;

/**
 * render turns a plan document into safe HTML: raw HTML is shown as text,
 * images become their alt text, only http, https and mailto links are
 * kept (marked data-external, so the app opens them in the system
 * browser), and DOMPurify removes anything else that could run. Each ATX
 * heading gets the anchor of core.Headings as id; in the Acceptance
 * criteria section, an item that starts with one of criteria gets that id
 * and a marker.
 */
export function render(markdown: string, criteria: string[] = []): Rendered {
  const slugger = new Slugger();
  const headings: Heading[] = [];
  let section = "";
  const marked = new Marked({
    gfm: true,
    renderer: {
      heading(this: { parser: { parseInline(t: Tokens.Generic[]): string } }, t: Tokens.Heading) {
        const inner = this.parser.parseInline(t.tokens);
        if (!atx.test(t.raw)) return `<h${t.depth}>${inner}</h${t.depth}>\n`;
        const id = slugger.slug(t.text.trim());
        section = id;
        headings.push({ level: t.depth, text: plain(inner), id });
        return `<h${t.depth} id="${escape(id)}">${inner}</h${t.depth}>\n`;
      },
      html(t: Tokens.HTML | Tokens.Tag) {
        return escape(t.text);
      },
      image(t: Tokens.Image) {
        return escape(t.text);
      },
      link(this: { parser: { parseInline(t: Tokens.Generic[]): string } }, t: Tokens.Link) {
        const inner = this.parser.parseInline(t.tokens);
        if (/^(https?:|mailto:)/i.test(t.href)) {
          return `<a href="${escape(t.href)}" data-external="true" rel="noreferrer">${inner}</a>`;
        }
        if (t.href.startsWith("#")) return `<a href="${escape(t.href)}">${inner}</a>`;
        return inner;
      },
      listitem(this: { parser: { parse(t: Tokens.Generic[]): string } }, item: Tokens.ListItem) {
        const inner = this.parser.parse(item.tokens);
        const m = section === "acceptance-criteria" ? criterion.exec(item.text) : null;
        if (m && criteria.includes(m[1])) {
          return `<li id="${m[1]}" class="criterion"><span class="criterion-id">${m[1]}</span>${inner.replace(new RegExp(`^(<p>)?${m[0].trim()}\s*`), "$1")}</li>\n`;
        }
        return `<li>${inner}</li>\n`;
      },
    },
  });
  const raw = marked.parse(markdown, { async: false }) as string;
  const html = DOMPurify.sanitize(raw, {
    FORBID_TAGS: ["img", "style", "iframe", "object", "embed", "form", "input", "button", "svg", "math"],
    FORBID_ATTR: ["style"],
    ALLOWED_URI_REGEXP: /^(?:https?:|mailto:|#)/i,
  });
  return { html, headings };
}

function plain(html: string): string {
  const d = document.createElement("div");
  d.innerHTML = DOMPurify.sanitize(html);
  return d.textContent ?? "";
}

/** withoutFrontMatter drops the YAML front matter of intent.md. */
export function withoutFrontMatter(doc: string): string {
  const m = /^---\r?\n[\s\S]*?\r?\n---\r?\n?/.exec(doc);
  return m ? doc.slice(m[0].length) : doc;
}

/**
 * activeHeading returns the id of the heading the reader is in: the last
 * one whose top is at or above the top of the view (plus a small margin),
 * else the first one.
 */
export function activeHeading(tops: { id: string; top: number }[], viewTop: number, margin = 8): string {
  let active = tops[0]?.id ?? "";
  for (const h of tops) {
    if (h.top <= viewTop + margin) active = h.id;
    else break;
  }
  return active;
}
