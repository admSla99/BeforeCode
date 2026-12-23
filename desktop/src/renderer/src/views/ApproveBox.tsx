import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { useAction } from "@/lib/action";
import type { PlanDetail } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

const box = "flex flex-col gap-1.5 border-t px-7 py-3";
const remark = "border-t px-7 py-2 text-muted-foreground";

/**
 * ApproveBox holds the Gates of the Desktop app: submit for a draft (ADR 0033)
 * and approve for a plan in review (ADR 0027). bfc decides through actions
 * whether the viewer may take them now; the box only follows it.
 */
export function ApproveBox({ plan, onApprove, onSubmit = async () => {} }: { plan: PlanDetail; onApprove: (note: string) => Promise<void>; onSubmit?: () => Promise<void> }) {
  const approve = plan.actions.find((a) => a.name === "approve");
  const submit = plan.actions.find((a) => a.name === "submit");
  // Under Self-approval bfc lets the author approve their draft in one step,
  // which submits it too (ADR 0049).
  const oneStep = plan.state === "draft" && approve?.allowed === true;
  const [note, setNote] = useState("");
  const { busy, error, run } = useAction();
  const viewer = `${plan.viewer.name} <${plan.viewer.email}>`;
  const failure = error && <ErrorMessage message={error} className="text-xs" />;

  function gate() {
    if (plan.state === "draft" && submit && !oneStep) {
      if (submit.allowed) {
        return (
          <form
            className={box}
            aria-label="Submit this plan for review"
            onSubmit={(e: FormEvent) => {
              e.preventDefault();
              void run(onSubmit);
            }}
          >
            <strong className="font-semibold">Submit for review</strong>
            <div className="flex items-center gap-3">
              <span className="flex-1 text-xs text-muted-foreground">The Approvals the review needs come from the repository's config. Submitting as {viewer}</span>
              <Button type="submit" variant="default" disabled={busy}>
                Submit
              </Button>
            </div>
            {failure}
          </form>
        );
      }
      // Only the plan author is told why a draft cannot be submitted.
      if (plan.viewer.email.toLowerCase() !== plan.author.email.toLowerCase()) return null;
      return (
        <div className={`${remark} whitespace-pre-wrap`} role="note">
          You cannot submit this plan now: {submit.reason}
        </div>
      );
    }
    if (!approve || (plan.state !== "in-review" && !oneStep)) return null;
    if (!approve.allowed) {
      return (
        <div className={`${remark} whitespace-pre-wrap`} role="note">
          You cannot approve this plan now: {approve.reason}
        </div>
      );
    }
    return (
      <form
        className={box}
        aria-label="Approve this plan"
        onSubmit={(e: FormEvent) => {
          e.preventDefault();
          void run(async () => {
            await onApprove(note.trim());
            setNote("");
          });
        }}
      >
        <strong className="font-semibold">Approve this plan</strong>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} rows={2} placeholder="Note (optional)" aria-label="Note" />
        <div className="flex items-center gap-3">
          <span className="flex-1 text-xs text-muted-foreground">
            {oneStep && "Approve submits the draft too. "}Approving as {viewer}
          </span>
          <Button type="submit" variant="default" disabled={busy}>
            Approve
          </Button>
        </div>
        {failure}
      </form>
    );
  }

  return (
    <>
      {plan.approvals_in_words.length > 0 && (
        <div className={remark} role="note" aria-label="Approved in words">
          {plan.approvals_in_words.map((a, i) => (
            <div key={i}>
              Approved by {a.email} through {a.agent}: <q>{a.words}</q>
            </div>
          ))}
        </div>
      )}
      {gate()}
    </>
  );
}
