import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { describe, expect, it } from "vitest";

// The look of the app (#330): each color is a token of style.css with a value
// for light and one for dark, and a view names tokens only.
const src = import.meta.dirname;
const css = readFileSync(join(src, "style.css"), "utf8");

type Color = [r: number, g: number, b: number, alpha: number];

function parse(value: string): Color {
  const hex = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(value);
  if (hex) return [...hex.slice(1).map((x) => parseInt(x, 16)), 1] as Color;
  const rgb = /^rgb\((\d+) (\d+) (\d+) \/ ([\d.]+)%\)$/.exec(value);
  if (rgb) return [+rgb[1], +rgb[2], +rgb[3], +rgb[4] / 100];
  throw new Error(`the test cannot read the color ${value}`);
}

/** tokens are the custom properties of the first :root block in text. */
function tokens(text: string): Record<string, string> {
  const block = /:root\s*{([^}]*)}/.exec(text)![1];
  return Object.fromEntries([...block.matchAll(/--([\w-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2]]));
}

const light = tokens(css);
const looks = { light, dark: { ...light, ...tokens(css.slice(css.indexOf("prefers-color-scheme: dark"))) } };

const over = (top: Color, base: Color): Color => [...[0, 1, 2].map((i) => top[i] * top[3] + base[i] * (1 - top[3])), 1] as Color;

function luminance(color: Color): number {
  const [r, g, b] = color.slice(0, 3).map((x) => (x / 255 <= 0.04045 ? x / 255 / 12.92 : ((x / 255 + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: Color, b: Color): number {
  const [bright, dim] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (bright + 0.05) / (dim + 0.05);
}

// Plan bfc-5gmf AC-13: each text on each surface it may lie on, also where a
// row or a button puts its fill between them.
describe.each(Object.entries(looks))("the %s look", (_, look) => {
  const color = (name: string) => parse(look[name] ?? `no --${name}`);

  it("gives each text a contrast of at least 4.5:1", () => {
    const low: string[] = [];
    const check = (name: string, text: Color, on: Color) => contrast(text, on) < 4.5 && low.push(`${name}: ${contrast(text, on).toFixed(2)}`);
    for (const text of ["foreground", "muted-foreground", "warning"]) {
      for (const surface of ["background", "sidebar", "card", "warning-background"]) {
        check(`${text} on ${surface}`, color(text), color(surface));
        for (const fill of ["muted", "accent"]) check(`${text} on ${fill} on ${surface}`, color(text), over(color(fill), color(surface)));
      }
    }
    check("primary-foreground on primary", color("primary-foreground"), color("primary"));
    expect(low).toEqual([]);
  });

  it("has grey for everything but what waits or failed", () => {
    const colored = Object.keys(look).filter((name) => /^(#|rgb)/.test(look[name]) && Math.max(...color(name).slice(0, 3)) - Math.min(...color(name).slice(0, 3)) > 12);
    expect(colored.sort()).toEqual(["warning", "warning-background"]);
  });
});

const sources = readdirSync(src, { recursive: true, encoding: "utf8" })
  .filter((name) => name.endsWith(".tsx"))
  .map((name) => ({ name: relative(".", name).replaceAll("\\", "/"), text: readFileSync(join(src, name), "utf8") }));

/** colorsNamed finds a color in code: one of Tailwind's palette, or a value. */
function colorsNamed(text: string): string[] {
  const hues = "red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose|slate|gray|zinc|neutral|stone";
  const classes = `\\b(?:bg|text|border(?:-[lrtbxy])?|outline|ring|fill|stroke|from|via|to|shadow|accent|caret|decoration|divide|placeholder)-(?:(?:${hues})-\\d+|black|white)\\b`;
  const values = `(?<=["'\\[])#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3,4})\\b|\\b(?:rgba?|hsla?|oklch|oklab|color-mix)\\(`;
  return text.match(new RegExp(`${classes}|${values}`, "g")) ?? [];
}

describe("the views", () => {
  it("name no color of their own", () => {
    expect(colorsNamed('<p className="text-red-500 border-l-blue-300 bg-[#fff] text-warning" style={{ color: "rgb(1 2 3)" }}>#12 of Task</p>')).toEqual(["text-red-500", "border-l-blue-300", "#fff", "rgb("]);
    expect(sources.length).toBeGreaterThan(10);
    expect(sources.flatMap(({ name, text }) => colorsNamed(text).map((c) => `${name}: ${c}`))).toEqual([]);
  });

  it("name only tokens that style.css has", () => {
    const has = new Set([...css.matchAll(/--color-([\w-]+):/g)].map((m) => m[1]));
    const gone = ["success", "destructive-background"].filter((t) => has.has(t));
    expect(gone).toEqual([]);
    const used = sources.flatMap(({ name, text }) => [...text.matchAll(/\b(?:bg|text|border|outline|ring)-(success|destructive(?:-background)?|warning(?:-background)?|sidebar)\b/g)].map((m) => ({ name, token: m[1] })));
    expect(used.filter((u) => !has.has(u.token))).toEqual([]);
  });
});
