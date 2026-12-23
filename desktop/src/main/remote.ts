// Where the repository of a clone is on GitHub, for the page of a pull
// request, which bfc names only by its number. This is no plan data, so it
// comes from git (ADR 0054).
import { execFile } from "node:child_process";

/**
 * gitHubURL is the page of the repository that a remote names, "" when it is
 * not on GitHub. A host without a dot is a name from the ssh config.
 */
export function gitHubURL(remote: string): string {
  const found = /^(?:(?:https?|ssh|git):\/\/(?:[^@/]*@)?([^/:]+)(?::\d+)?\/|(?:[^@/\\]+@)?([^@/\\:]{2,}):)([\w.-]+)\/([\w.-]+?)(?:\.git)?\/?$/.exec(remote.trim());
  if (!found) return "";
  const [, host = "", alias = "", owner, name] = found;
  if (host ? host !== "github.com" : alias.includes(".") && alias !== "github.com") return "";
  return `https://github.com/${owner}/${name}`;
}

/** repositoryURL is gitHubURL of the remote origin of the clone in dir. */
export async function repositoryURL(dir: string): Promise<string> {
  const remote = await new Promise<string>((resolve) => {
    execFile("git", ["remote", "get-url", "origin"], { cwd: dir, windowsHide: true, timeout: 10_000 }, (_error, out) => resolve(String(out)));
  });
  const url = gitHubURL(remote);
  if (!url) throw new Error("This clone has no remote origin on GitHub.");
  return url;
}
