import { execFileSync } from "node:child_process";
import { expect, it } from "vitest";
import { tempDir } from "../../test/fake";
import { gitHubURL, repositoryURL } from "./remote";

// Plan bfc-5gmf: a merge leads to its pull request on GitHub.
it.each([
  ["https://github.com/ada/shop.git", "https://github.com/ada/shop"],
  ["https://ada:secret@github.com/ada/shop", "https://github.com/ada/shop"],
  ["git@github.com:ada/shop.git", "https://github.com/ada/shop"],
  ["ssh://git@github.com:22/ada/shop.git/", "https://github.com/ada/shop"],
  ["work:ada/shop.js", "https://github.com/ada/shop.js"],
])("reads %s", (remote, want) => expect(gitHubURL(remote)).toBe(want));

it.each(["", "C:/work/remote.git", "C:\\work\\remote.git", "/srv/git/shop.git", "../shop", "https://example.com/ada/shop", "git@gitlab.com:ada/shop.git", "javascript:alert(1)", "https://github.com/ada"])("has no page for %s", (remote) =>
  expect(gitHubURL(remote)).toBe(""),
);

it("asks git for the remote of the clone, and says when it has none on GitHub", async () => {
  const dir = tempDir();
  const git = (...args: string[]) => execFileSync("git", ["-C", dir, ...args], { stdio: "ignore" });
  git("init", "-q");
  await expect(repositoryURL(dir)).rejects.toThrow("This clone has no remote origin on GitHub.");
  git("remote", "add", "origin", "git@github.com:ada/shop.git");
  expect(await repositoryURL(dir)).toBe("https://github.com/ada/shop");
});
