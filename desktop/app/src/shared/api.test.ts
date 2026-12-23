import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { expect, it } from "vitest";
import { callNames, eventNames } from "./api";

// While the Wails app is in the repository, its generated bindings are the
// list of what this app must offer. These tests go away with it.
const bindings = resolve(import.meta.dirname, "../../../frontend/bindings");
const wails = (file: string) => readFileSync(resolve(bindings, "github.com/admSla99/BeforeCode/desktop/internal/service", file), "utf8");

// AC-1: every call of the Wails service has its counterpart. StopAll is not
// the window's: the main process runs it when the app closes. OpenURL and
// CopyText came from the Wails runtime.
it("offers every call of the Wails service", () => {
  const go = [...wails("service.ts").matchAll(/^export function (\w+)\(/gm)].map((m) => m[1]);
  expect(go.length).toBeGreaterThan(20);
  expect([...callNames].sort()).toEqual([...go.filter((n) => n !== "StopAll"), "OpenURL", "CopyText"].sort());
});

it("has every event of the Wails service", () => {
  const go = [...readFileSync(resolve(bindings, "events/index.ts"), "utf8").matchAll(/^export const \w+ = "(\w+)";/gm)].map((m) => m[1]);
  expect([...eventNames].sort()).toEqual(go.sort());
});

/** fields reads "Name" -> its fields from the interfaces of a source file. */
function fields(source: string): Map<string, string[]> {
  const out = new Map<string, string[]>();
  for (const [, name, parent, body] of source.matchAll(/^export interface (\w+)(?: extends (\w+))? \{\n([\s\S]*?)^\}/gm)) {
    const own = [...body.matchAll(/^\s*"?(\w+)"?: /gm)].map((m) => m[1]);
    out.set(name, [...(parent ? out.get(parent)! : []), ...own].sort());
  }
  return out;
}

it("has every type of the Wails service with the same fields", () => {
  const ours = fields(readFileSync(resolve(import.meta.dirname, "types.ts"), "utf8"));
  const go = fields(wails("models.ts"));
  expect(go.size).toBeGreaterThan(20);
  expect(Object.fromEntries(ours)).toEqual(Object.fromEntries(go));
});
