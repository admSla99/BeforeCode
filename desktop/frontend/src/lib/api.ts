// The calls into the Go service and the runtime. Components get data as
// props, so tests render them without the Wails runtime.
import { Browser, Clipboard } from "@wailsio/runtime";

export * as Service from "../../bindings/github.com/admSla99/BeforeCode/desktop/internal/service/service.js";
export type { BfcStatus, Plan, Person, PlanDetail, Ref, Message, SyncResult, TurnEvent, Action, GateResult, InboxData, InboxTask, InboxPlan, InboxSubmit, ApprovalInWords, InboxQuestion, FirstmateEvent, FirstmateTurn, FirstmateLogEvent, Work, WorkPlan, WorkTask, WorkStep } from "../../bindings/github.com/admSla99/BeforeCode/desktop/internal/service/models.js";

/** openURL opens a link in the system browser, never inside the app. */
export function openURL(url: string): void {
  void Browser.OpenURL(url);
}

/** copyText puts text on the clipboard. */
export function copyText(text: string): Promise<void> {
  return Clipboard.SetText(text);
}
