import { mkdirSync, writeFileSync } from "node:fs";
import { delimiter, dirname, join } from "node:path";
import { describe, expect, it } from "vitest";
import { tempDir } from "../../test/fake";
import { find, lookPath } from "./find";
import { NotFoundError } from "./bfc";

// The cases of desktop/internal/bfccli/find_test.go.

function writeExe(path: string): string {
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, "bfc", { mode: 0o755 });
  return path;
}

const onPath = (path: string) => () => path || null;

describe("find", () => {
  it.each(["win32", "linux", "darwin"] as const)("takes the bfc next to the executable before PATH on %s", (platform) => {
    const dir = tempDir();
    const [name, exe] = platform === "win32" ? ["bfc.exe", "BeforeCode.exe"] : ["bfc", "BeforeCode"];
    const want = writeExe(join(dir, name));
    expect(find(join(dir, exe), platform, onPath("/usr/local/bin/bfc"))).toBe(want);
  });

  it("looks beside the .app bundle, only on macOS", () => {
    const dir = tempDir();
    const want = writeExe(join(dir, "bfc"));
    const exe = writeExe(join(dir, "BeforeCode.app", "Contents", "MacOS", "BeforeCode"));
    expect(find(exe, "darwin", onPath("/opt/homebrew/bin/bfc"))).toBe(want);
    expect(find(exe, "linux", onPath("/usr/bin/bfc"))).toBe("/usr/bin/bfc");
  });

  it("prefers the bfc inside the bundle to the one beside it", () => {
    const dir = tempDir();
    writeExe(join(dir, "bfc"));
    const macos = join(dir, "BeforeCode.app", "Contents", "MacOS");
    const want = writeExe(join(macos, "bfc"));
    expect(find(join(macos, "BeforeCode"), "darwin", onPath(""))).toBe(want);
  });

  it("takes the one on PATH when none is next to it", () => {
    expect(find(join(tempDir(), "BeforeCode"), "linux", onPath("/usr/local/bin/bfc"))).toBe("/usr/local/bin/bfc");
  });

  it("names the places it looked", () => {
    const dir = tempDir();
    const exe = join(dir, "BeforeCode.app", "Contents", "MacOS", "BeforeCode");
    let error: unknown;
    try {
      find(exe, "darwin", onPath(""));
    } catch (e) {
      error = e;
    }
    expect(error).toBeInstanceOf(NotFoundError);
    expect((error as Error).message).toBe(`bfc was not found next to the app or on PATH: looked in ${dirname(exe)}, ${dir}, PATH`);
  });

  it("skips a directory named bfc", () => {
    const dir = tempDir();
    mkdirSync(join(dir, "bfc"));
    expect(find(join(dir, "BeforeCode"), "linux", onPath("/usr/bin/bfc"))).toBe("/usr/bin/bfc");
  });

  it.skipIf(process.platform === "win32")("skips a file without the executable bit", () => {
    const dir = tempDir();
    writeFileSync(join(dir, "bfc"), "bfc", { mode: 0o644 });
    expect(find(join(dir, "BeforeCode"), process.platform, onPath("/usr/bin/bfc"))).toBe("/usr/bin/bfc");
  });
});

describe("lookPath", () => {
  it("takes the first bfc on PATH and no relative place", () => {
    const [empty, first, second] = [tempDir(), tempDir(), tempDir()];
    const name = process.platform === "win32" ? "bfc.exe" : "bfc";
    const want = writeExe(join(first, name));
    writeExe(join(second, name));
    expect(lookPath(["", ".", empty, first, second].join(delimiter), process.platform)).toBe(want);
    expect(lookPath(empty, process.platform)).toBeNull();
    expect(lookPath(undefined, process.platform)).toBeNull();
  });
});
