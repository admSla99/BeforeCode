import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/svelte";
import PlanList from "./PlanList.svelte";
import type { Plan } from "./api";

const plan = (short_id: string, title: string, state: string, name: string): Plan => ({
  short_id, title, state, author: { name, email: name.toLowerCase() + "@example.com" }, labels: [], last_activity: "",
});

describe("PlanList", () => {
  // AC-3: the plans of bfc list --json, in its order, with Short ID,
  // title, state and author.
  it("lists the plans in the order bfc gives them", () => {
    render(PlanList, { plans: [plan("bfc-2bbb", "Second", "in-review", "Ada"), plan("bfc-1aaa", "First", "draft", "Ben")] });
    const rows = screen.getAllByRole("row").slice(1).map((r) => Array.from(r.querySelectorAll("td"), (c) => c.textContent?.trim()).join(" "));
    expect(rows).toEqual(["bfc-2bbb Second in-review Ada", "bfc-1aaa First draft Ben"]);
  });

  it("names the author by email without a name", () => {
    const p = plan("bfc-3ccc", "Third", "approved", "");
    p.author.email = "cy@example.com";
    render(PlanList, { plans: [p] });
    expect(screen.getByText("cy@example.com")).toBeTruthy();
  });

  it("says when there are no plans", () => {
    render(PlanList, { plans: [] });
    expect(screen.getByText(/no plans yet/)).toBeTruthy();
  });
});

describe("PlanList opening", () => {
  // bfc-9gfj AC-2: a plan opens from the list.
  it("opens a plan on click", async () => {
    const { fireEvent } = await import("@testing-library/svelte");
    const opened: string[] = [];
    render(PlanList, { plans: [plan("bfc-2bbb", "Second", "in-review", "Ada")], onopen: (id: string) => opened.push(id) });
    await fireEvent.click(screen.getByText("Second"));
    expect(opened).toEqual(["bfc-2bbb"]);
  });
});
