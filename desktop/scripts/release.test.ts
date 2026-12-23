import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { dump, load } from "js-yaml";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { assetNames, checkAssets, checkBundled, unpackBfc } from "./release.mjs";

let dir: string;
beforeEach(() => {
  dir = mkdtempSync(join(tmpdir(), "bfc-release-"));
});
afterEach(() => rmSync(dir, { recursive: true, force: true }));

const sha512 = (data: string) => createHash("sha512").update(data).digest("base64");

/** release writes the assets of v1.2.3 as electron-builder names them. */
function release(version = "1.2.3"): void {
  const put = (name: string) => {
    const data = `the bytes of ${name}`;
    writeFileSync(join(dir, name), data);
    return { url: name, sha512: sha512(data), size: Buffer.byteLength(data) };
  };
  const exe = `BeforeCode-${version}-windows-x64.exe`;
  writeFileSync(join(dir, `${exe}.blockmap`), "blocks");
  writeFileSync(join(dir, "latest.yml"), dump({ version, files: [put(exe)] }));
  const linux = [put("BeforeCode-linux-x86_64.AppImage"), put(`BeforeCode-${version}-linux-amd64.deb`)];
  writeFileSync(join(dir, "latest-linux.yml"), dump({ version, files: linux }));
}

type Info = { version: string; files: { url: string; sha512: string; size: number }[] };
function edit(name: string, change: (info: Info) => void): void {
  const info = load(readFileSync(join(dir, name), "utf8")) as Info;
  change(info);
  writeFileSync(join(dir, name), dump(info));
}

describe("AC-8: a release is published only when complete", () => {
  it("accepts all the packages and their latest*.yml", () => {
    release();
    expect(() => checkAssets("v1.2.3", dir)).not.toThrow();
  });

  it.each(assetNames("1.2.3"))("rejects a release without %s", (name) => {
    release();
    rmSync(join(dir, name));
    expect(() => checkAssets("v1.2.3", dir)).toThrow(`${name} is missing`);
  });

  it("rejects a package that is not the one its latest.yml sums", () => {
    release();
    const name = "BeforeCode-1.2.3-windows-x64.exe";
    writeFileSync(join(dir, name), `the bytes of ${name}`.toUpperCase());
    expect(() => checkAssets("v1.2.3", dir)).toThrow(`SHA-512 of ${name}`);
  });

  it("rejects a package of another size", () => {
    release();
    edit("latest.yml", (i) => (i.files[0].size += 1));
    expect(() => checkAssets("v1.2.3", dir)).toThrow("size of BeforeCode-1.2.3-windows-x64.exe");
  });

  it("rejects a latest-linux.yml without the .deb", () => {
    release();
    edit("latest-linux.yml", (i) => i.files.pop());
    expect(() => checkAssets("v1.2.3", dir)).toThrow("latest-linux.yml does not list BeforeCode-1.2.3-linux-amd64.deb");
  });

  it.each([
    ["win32", "latest-linux.yml", "BeforeCode-1.2.3-windows-x64.exe.blockmap"],
    ["linux", "latest.yml", "BeforeCode-linux-x86_64.AppImage"],
  ])("asks a build on %s for its own files only", (platform, other, own) => {
    release();
    rmSync(join(dir, other));
    expect(() => checkAssets("v1.2.3", dir, platform)).not.toThrow();
    rmSync(join(dir, own));
    expect(() => checkAssets("v1.2.3", dir, platform)).toThrow(`${own} is missing`);
  });

  it("rejects a latest.yml of another version", () => {
    release();
    edit("latest.yml", (i) => (i.version = "1.2.2"));
    expect(() => checkAssets("v1.2.3", dir)).toThrow("latest.yml is of 1.2.2, not 1.2.3");
  });
});

describe("the bfc of the tag", () => {
  const name = process.platform === "win32" ? "bfc.exe" : "bfc";

  /** archive writes the archive GoReleaser makes for this system, with the tar of the system. */
  function archive(): string {
    const dist = join(dir, "dist");
    const files = join(dir, "files");
    mkdirSync(dist);
    mkdirSync(files);
    writeFileSync(join(files, name), "bfc of the tag");
    writeFileSync(join(files, "LICENSE"), "license");
    if (process.platform === "win32") {
      const tar = join(process.env.SystemRoot!, "System32", "tar.exe");
      execFileSync(tar, ["-a", "-cf", join(dist, "bfc_1.2.3_windows_amd64.zip"), "-C", files, name, "LICENSE"]);
    } else {
      execFileSync("tar", ["-czf", join(dist, "bfc_1.2.3_linux_amd64.tar.gz"), "-C", files, name, "LICENSE"]);
    }
    return dist;
  }

  it.runIf(process.platform !== "darwin")("is taken alone from the GoReleaser archive", () => {
    const out = join(dir, "out");
    mkdirSync(out);
    writeFileSync(join(out, "stale"), "of an earlier run");
    unpackBfc("v1.2.3", archive(), out, process.platform);
    expect(readFileSync(join(out, name), "utf8")).toBe("bfc of the tag");
    expect(existsSync(join(out, "LICENSE"))).toBe(false);
    expect(existsSync(join(out, "stale"))).toBe(false);
  });

  it("must have its archive", () => {
    expect(() => unpackBfc("v1.2.3", dir, join(dir, "out"), "linux")).toThrow("bfc_1.2.3_linux_amd64.tar.gz not found");
  });

  it("must be in the packed app", () => {
    expect(() => checkBundled(dir, "1.2.3", "linux", () => "bfc v1.2.3\n")).toThrow("the app has no bfc");
  });

  it("must print the version of the app", () => {
    writeFileSync(join(dir, "bfc.exe"), "");
    expect(() => checkBundled(dir, "1.2.3", "win32", () => "bfc v1.2.2\n")).toThrow('printed "bfc v1.2.2", want "bfc v1.2.3"');
    expect(() => checkBundled(dir, "1.2.3", "win32", () => "bfc v1.2.3\n")).not.toThrow();
  });
});

describe("electron-builder.yml", () => {
  const config = load(readFileSync(join(import.meta.dirname, "..", "electron-builder.yml"), "utf8")) as Record<string, any>;
  const named = (pattern: string, arch: string, ext: string) =>
    pattern.replace("${version}", "1.2.3").replace("${arch}", arch).replace("${ext}", ext);

  it("names the packages as the release check expects them", () => {
    const names = [
      named(config.nsis.artifactName, "x64", "exe"),
      named(config.appImage.artifactName, "x86_64", "AppImage"),
      named(config.deb.artifactName, "amd64", "deb"),
    ];
    expect(assetNames("1.2.3")).toEqual(expect.arrayContaining(names));
  });

  it("AC-1: installs for one user with one click and no administrator", () => {
    expect(config.nsis).toMatchObject({ oneClick: true, perMachine: false, runAfterFinish: true });
  });

  it("AC-2: asks for no --no-sandbox", () => {
    expect(config.appImage.executableArgs).toEqual([]);
    expect(config.linux.executableArgs).toBeUndefined();
  });

  it("AC-3: publishes latest.yml to GitHub releases, unsigned", () => {
    expect(config.publish).toEqual({ provider: "github", owner: "admSla99", repo: "BeforeCode" });
    // A pre-release tag would name its files rc.yml.
    expect(config.detectUpdateChannel).toBe(false);
    expect(config.win.verifyUpdateCodeSignature).toBe(false);
  });
});
