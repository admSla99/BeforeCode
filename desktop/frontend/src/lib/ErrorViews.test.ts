import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/svelte";
import ErrorMessage from "./ErrorMessage.svelte";
import BfcVersion from "./BfcVersion.svelte";

describe("ErrorMessage", () => {
  // AC-4: bfc's error text is shown as it is.
  it("shows bfc's text", () => {
    render(ErrorMessage, { message: "not a git repository (or any of the parent directories)" });
    expect(screen.getByRole("alert").textContent).toBe("not a git repository (or any of the parent directories)");
  });
});

describe("BfcVersion", () => {
  // AC-2: the version, or that bfc was not found and where to get it.
  it("shows the version", () => {
    render(BfcVersion, { status: { found: true, version: "v0.4.0", error: "", installURL: "" } });
    expect(screen.getByText("bfc v0.4.0")).toBeTruthy();
  });

  it("says bfc was not found and links the install instructions", () => {
    render(BfcVersion, { status: { found: false, version: "", error: "bfc was not found on PATH.", installURL: "https://example.com/install" } });
    expect(screen.getByRole("alert").textContent).toContain("bfc was not found on PATH.");
    expect(screen.getByRole("link").getAttribute("href")).toBe("https://example.com/install");
  });
});
