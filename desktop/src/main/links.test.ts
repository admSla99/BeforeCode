import { expect, it } from "vitest";
import { isExternal } from "./links";

// AC-6: only http, https and mailto leave the app.
it.each(["https://example.com/a", "http://localhost:8080", "MAILTO:ada@example.com"])("opens %s", (url) => {
  expect(isExternal(url)).toBe(true);
});

it.each(["javascript:alert(1)", "file:///C:/Windows/System32/calc.exe", "data:text/html,x", "ms-settings:", "vbscript:x", "bfc-app://app/", "#approach", "", "example.com"])(
  "does not open %j",
  (url) => {
    expect(isExternal(url)).toBe(false);
  },
);
