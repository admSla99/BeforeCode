import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterAll, beforeAll, expect, it } from "vitest";
import { policy, serve } from "./assets";

let dir: string;
beforeAll(() => {
  dir = mkdtempSync(join(tmpdir(), "assets"));
  mkdirSync(join(dir, "root", "assets"), { recursive: true });
  writeFileSync(join(dir, "secret.html"), "secret");
  writeFileSync(join(dir, "root", "index.html"), "<p>hi</p>");
  writeFileSync(join(dir, "root", "assets", "index.js"), "1");
  writeFileSync(join(dir, "root", "notes.txt"), "x");
});
afterAll(() => rmSync(dir, { recursive: true, force: true }));

// AC-6: each file comes with the content security policy.
it("serves the files of the window with the policy", async () => {
  const page = await serve(join(dir, "root"), "bfc-app://app/index.html");
  expect(page.status).toBe(200);
  expect(await page.text()).toBe("<p>hi</p>");
  expect(page.headers.get("Content-Type")).toContain("text/html");
  expect(page.headers.get("Content-Security-Policy")).toBe(policy);
  expect((await serve(join(dir, "root"), "bfc-app://app/assets/index.js")).headers.get("Content-Type")).toContain("text/javascript");
});

it.each(["bfc-app://app/..%2fsecret.html", "bfc-app://app/..%5csecret.html", "bfc-app://other/index.html", "bfc-app://app/gone.html", "bfc-app://app/notes.txt", "bfc-app://app/", "bfc-app://app/%"])(
  "serves nothing for %s",
  async (url) => {
    const r = await serve(join(dir, "root"), url);
    expect(r.status).toBe(404);
    expect(await r.text()).not.toContain("secret");
  },
);

it("allows no inline and no foreign code", () => {
  expect(policy).toContain("default-src 'none'");
  expect(policy).not.toContain("unsafe");
  expect(policy).not.toContain("*");
});
