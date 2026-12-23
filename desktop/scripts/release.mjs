// What a release of the Desktop app needs beside electron-builder
// (plan bfc-efwv, .github/workflows/release.yml):
//
//   node scripts/release.mjs unpack <tag> <dist>  takes the bfc of the tag from
//       GoReleaser's dist/ into build/bfc, for electron-builder to pack
//   node scripts/release.mjs check <tag> <dir> [win32|linux]
//       fails unless <dir> has every package of the release, or of that system,
//       and latest*.yml that match them
//
// electron-builder runs the default export on each app it packs.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, rmSync, statSync } from "node:fs";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { load } from "js-yaml";

/** versionOf is a tag such as v1.2.3 without its "v". */
const versionOf = (tag) => tag.replace(/^v/, "");

/** packages lists the packages each latest*.yml must name. */
const packages = (version) => ({
  "latest.yml": [`BeforeCode-${version}-windows-x64.exe`],
  "latest-linux.yml": ["BeforeCode-linux-x86_64.AppImage", `BeforeCode-${version}-linux-amd64.deb`],
});

/** assetNames are the files a release has for the Desktop app. */
export function assetNames(version) {
  const sums = packages(version);
  // The blockmap lets the installed app download only what changed.
  return [...Object.values(sums).flat(), `BeforeCode-${version}-windows-x64.exe.blockmap`, ...Object.keys(sums)];
}

/**
 * checkAssets fails unless dir has the whole Desktop app of the tag, or, with
 * a platform (win32 or linux), what a build on that system makes.
 */
export function checkAssets(tag, dir, platform) {
  const version = versionOf(tag);
  const ymlOf = { win32: "latest.yml", linux: "latest-linux.yml" };
  if (platform && !ymlOf[platform]) throw new Error(`no packages for ${platform}`);
  const sums = Object.entries(packages(version)).filter(([yml]) => !platform || yml === ymlOf[platform]);
  const built = sums.flatMap(([yml, names]) => [yml, ...names]);
  // A blockmap belongs to its package.
  for (const name of assetNames(version).filter((n) => built.includes(n.replace(/\.blockmap$/, "")))) {
    if (!existsSync(join(dir, name))) throw new Error(`${name} is missing`);
  }
  for (const [yml, names] of sums) {
    const info = load(readFileSync(join(dir, yml), "utf8"));
    if (info?.version !== version) throw new Error(`${yml} is of ${info?.version}, not ${version}`);
    for (const name of names) {
      const file = info.files?.find((f) => f.url === name);
      if (!file) throw new Error(`${yml} does not list ${name}`);
      const path = join(dir, name);
      if (statSync(path).size !== file.size) throw new Error(`${yml} has another size of ${name}`);
      const sum = createHash("sha512").update(readFileSync(path)).digest("base64");
      if (sum !== file.sha512) throw new Error(`${yml} has another SHA-512 of ${name}`);
    }
  }
}

/** unpackBfc puts the bfc of the tag's archive for platform, and nothing else, into out. */
export function unpackBfc(tag, dist, out, platform) {
  const [goos, ext, bfc] = platform === "win32" ? ["windows", "zip", "bfc.exe"] : ["linux", "tar.gz", "bfc"];
  const archive = join(dist, `bfc_${versionOf(tag)}_${goos}_amd64.${ext}`);
  if (!existsSync(archive)) throw new Error(`${archive} not found`);
  rmSync(out, { recursive: true, force: true });
  mkdirSync(out, { recursive: true });
  // On Windows the tar of the system reads zip files; Git's does not.
  const tar = process.platform === "win32" ? join(process.env.SystemRoot ?? "C:\\Windows", "System32", "tar.exe") : "tar";
  execFileSync(tar, ["-xf", archive, "-C", out, bfc]);
}

const runVersion = (path) => execFileSync(path, ["version"], { encoding: "utf8" });

/** checkBundled fails unless the packed app brings the bfc of its own version. */
export function checkBundled(resources, version, platform, run = runVersion) {
  const path = join(resources, platform === "win32" ? "bfc.exe" : "bfc");
  if (!existsSync(path)) throw new Error(`the app has no bfc: ${path} is missing`);
  const got = run(path).trim();
  if (got !== `bfc v${version}`) throw new Error(`the bundled bfc version printed "${got}", want "bfc v${version}"`);
}

/** The afterPack hook of electron-builder. A release has no macOS app. */
export default function afterPack({ appOutDir, electronPlatformName, packager }) {
  if (electronPlatformName === "darwin") return;
  checkBundled(join(appOutDir, "resources"), packager.appInfo.version, electronPlatformName);
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  const [command, tag, dir, platform] = process.argv.slice(2);
  try {
    if (command === "unpack" && dir) unpackBfc(tag, dir, join(import.meta.dirname, "..", "build", "bfc"), process.platform);
    else if (command === "check" && dir) checkAssets(tag, dir, platform);
    else throw new Error("usage: release.mjs unpack <tag> <dist> | check <tag> <dir> [win32|linux]");
  } catch (e) {
    console.error(`release.mjs: ${e.message}`);
    process.exit(1);
  }
}
