// The calls into the Go service. Components get data as props, so tests
// render them without the Wails runtime.
export * as Service from "../../bindings/github.com/admSla99/BeforeCode/desktop/internal/service/service.js";
export type { BfcStatus, Plan, Person } from "../../bindings/github.com/admSla99/BeforeCode/desktop/internal/service/models.js";
