import { describe, expect, it } from "vitest";
import { render, withoutFrontMatter, activeHeading } from "./markdown";
// The Go test in internal/core reads this file of the Wails app too.
import fixture from "../../../../../frontend/src/lib/anchors.fixture.json";

describe("render", () => {
  // AC-5: the anchors of core.Headings; the Go test in internal/core
  // checks the same fixture.
  it("gives each heading the anchor core.Headings gives it", () => {
    const { html, headings } = render(fixture.markdown, ["AC-1"]);
    expect(headings.map((h) => h.id)).toEqual(fixture.anchors);
    const doc = new DOMParser().parseFromString(html, "text/html");
    expect(Array.from(doc.querySelectorAll("h1,h2,h3"), (h) => h.id)).toEqual(fixture.anchors);
  });

  // AC-5: a criterion gets the id AC-n and a visible marker.
  it("marks the acceptance criteria", () => {
    const { html } = render("## Tasks\n\n- AC-9: not a criterion here\n\n## Acceptance criteria\n\n- AC-1: It works.\n- AC-2: It is fast.\n- Other\n", ["AC-1", "AC-2"]);
    const doc = new DOMParser().parseFromString(html, "text/html");
    const items = Array.from(doc.querySelectorAll("li.criterion"));
    expect(items.map((li) => li.id)).toEqual(["AC-1", "AC-2"]);
    expect(items[0].querySelector(".criterion-id")?.textContent).toBe("AC-1");
    expect(items[0].textContent).toMatch(/^AC-1\s*It works\.$/);
    expect(doc.getElementById("AC-9")).toBeNull();
  });

  // AC-3: Markdown renders as formatted text.
  it("renders lists, code, tables and links", () => {
    const { html } = render("Text **bold**\n\n- one\n- two\n\n```go\nfmt.Println()\n```\n\n| a | b |\n| - | - |\n| 1 | 2 |\n\n[site](https://example.com)\n");
    const doc = new DOMParser().parseFromString(html, "text/html");
    expect(doc.querySelectorAll("li")).toHaveLength(2);
    expect(doc.querySelector("pre code")?.textContent).toContain("fmt.Println()");
    expect(doc.querySelectorAll("td")).toHaveLength(2);
    expect(doc.querySelector("strong")?.textContent).toBe("bold");
    const a = doc.querySelector("a");
    expect(a?.getAttribute("href")).toBe("https://example.com");
    expect(a?.dataset.external).toBe("true");
  });

  // AC-6: no script, event handler, raw HTML or remote content.
  it("never renders HTML from the document", () => {
    const { html } = render('# Hi\n\n<script>alert(1)</script>\n\n<b onclick="x()">bold</b> <img src="https://evil.example/x.png" onerror="y()">\n\n![pic](https://evil.example/p.png)\n\n[js](javascript:alert(1))\n');
    const doc = new DOMParser().parseFromString(html, "text/html");
    expect(doc.querySelector("script, img, b, [onclick], [onerror]")).toBeNull();
    expect(doc.body.textContent).toContain("<script>alert(1)</script>");
    expect(doc.querySelector('a[href^="javascript"]')).toBeNull();
    expect(html).not.toContain("evil.example/p.png");
  });
});

describe("withoutFrontMatter", () => {
  it("drops the front matter of intent.md", () => {
    expect(withoutFrontMatter("---\ntitle: Pay\nlabels: [a]\n---\n\n## Problem\n")).toBe("\n## Problem\n");
    expect(withoutFrontMatter("## Problem\n")).toBe("## Problem\n");
  });
});

describe("activeHeading", () => {
  // AC-7: the highlighted entry follows the scroll position.
  it("is the last heading above the top of the view", () => {
    const tops = [{ id: "a", top: 0 }, { id: "b", top: 400 }, { id: "c", top: 900 }];
    expect(activeHeading(tops, 0)).toBe("a");
    expect(activeHeading(tops, 450)).toBe("b");
    expect(activeHeading(tops, 2000)).toBe("c");
    expect(activeHeading([], 0)).toBe("");
  });
});
