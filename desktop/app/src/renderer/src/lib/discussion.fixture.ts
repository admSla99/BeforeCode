import type { Message, Ref } from "@shared/types";

// Messages as bfc show --json prints them, oldest first.
const base = { agent: "", to: [], reply_to: "", ref: "", options: [], recommended: null, skipped: false, answered: null, skipped_by: null };
const ada = { name: "Ada Lovelace", email: "ada@example.com" };
const ben = { name: "Ben Bitdiddle", email: "ben@example.com" };

export const refs: Ref[] = [
  { label: "intent.md", ref: "intent.md" },
  { label: "## Context", ref: "plan.md#context" },
  { label: "## Acceptance criteria", ref: "plan.md#acceptance-criteria" },
  { label: "AC-1: It works.", ref: "plan.md#AC-1" },
];

export const messages: Message[] = [
  { ...base, id: "01A", author: ben, at: "2026-12-09T09:00:00Z", ref: "plan.md#context", body: "Why Stripe?", to: ["ada@example.com"], answered: true },
  { ...base, id: "01B", author: ada, at: "2026-12-09T09:05:00Z", body: "Grill: which currency?", to: ["ada@example.com"], answered: false, options: ["EUR", "USD"], recommended: "EUR" },
  { ...base, id: "01C", author: ada, at: "2026-12-09T09:10:00Z", reply_to: "01A", body: "Because of **cards**." },
  { ...base, id: "01D", author: ben, at: "2026-12-09T09:12:00Z", reply_to: "01C", body: "OK." },
  { ...base, id: "01E", author: ben, at: "2026-12-09T09:20:00Z", ref: "plan.md#rollout", body: "On a removed section." },
  { ...base, id: "01F", author: ada, at: "2026-12-09T09:30:00Z", agent: "claude-code", reply_to: "01B", body: "EUR." },
  { ...base, id: "01G", author: ben, at: "2026-12-09T09:40:00Z", to: ["ben@example.com"], answered: true, skipped_by: ben, body: "Skip me?" },
];
