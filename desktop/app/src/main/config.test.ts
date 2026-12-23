import { mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { isAbsolute, join } from "node:path";
import { describe, expect, it } from "vitest";
import { tempDir } from "../../test/fake";
import { recordBfc, userConfigDir } from "./config";

// AC-7: the directory of os.UserConfigDir in Go, which the Wails app uses.
describe("userConfigDir", () => {
  it("is the one Go names", () => {
    expect(userConfigDir({ APPDATA: "C:\\Users\\ada\\AppData\\Roaming" }, "win32", "")).toBe("C:\\Users\\ada\\AppData\\Roaming");
    expect(userConfigDir({ XDG_CONFIG_HOME: "/x" }, "darwin", "/Users/ada")).toBe(join("/Users/ada", "Library", "Application Support"));
    expect(userConfigDir({ XDG_CONFIG_HOME: "/x" }, "linux", "/home/ada")).toBe("/x");
    expect(userConfigDir({}, "linux", "/home/ada")).toBe(join("/home/ada", ".config"));
  });

  it("refuses what Go refuses", () => {
    expect(() => userConfigDir({}, "win32", "C:\\Users\\ada")).toThrow("APPDATA");
    expect(() => userConfigDir({ XDG_CONFIG_HOME: "x" }, "linux", "/home/ada")).toThrow("XDG_CONFIG_HOME");
  });
});

// The cases of desktop/internal/bfccli/record_test.go.
describe("recordBfc", () => {
  const read = (config: string) => (JSON.parse(readFileSync(join(config, "bfc", "desktop.json"), "utf8")) as { bfc: string[] }).bfc;

  it("adds the path once and keeps the others", () => {
    const config = tempDir();
    const [a, b] = [join(tempDir(), "bfc"), join(tempDir(), "bfc")];
    for (const path of [a, b, a]) recordBfc(config, path);
    expect(read(config)).toEqual([a, b]);
    expect(readdirSync(join(config, "bfc"))).toEqual(["desktop.json"]);
  });

  it("makes the path absolute", () => {
    const config = tempDir();
    recordBfc(config, "bfc");
    expect(read(config)).toHaveLength(1);
    expect(isAbsolute(read(config)[0])).toBe(true);
  });

  it("leaves a broken file alone and reports it", () => {
    const config = tempDir();
    const file = join(config, "bfc", "desktop.json");
    mkdirSync(join(config, "bfc"));
    writeFileSync(file, "{not json");
    expect(() => recordBfc(config, join(config, "bfc.exe"))).toThrow(file);
    expect(readFileSync(file, "utf8")).toBe("{not json");
  });

  it("takes a file without a list for an empty one", () => {
    const config = tempDir();
    mkdirSync(join(config, "bfc"));
    writeFileSync(join(config, "bfc", "desktop.json"), '{"bfc":null}');
    recordBfc(config, join(config, "bfc.exe"));
    expect(read(config)).toEqual([join(config, "bfc.exe")]);
  });
});
