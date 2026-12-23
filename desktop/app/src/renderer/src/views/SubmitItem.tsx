import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/action";
import type { InboxPlan } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";
import { Line } from "./Line";

interface Props {
  plan: InboxPlan;
  inReview: boolean;
  oneStep?: boolean;
  onOpen: (id: string) => void;
  onSubmit: (id: string) => Promise<void>;
  onApprove: (id: string) => Promise<void>;
}

/**
 * SubmitItem is a draft the developer wrote that waits only for them to submit
 * it (#265). Where bfc says so (oneStep, under Self-approval) one Approve
 * submits and approves it (ADR 0049). A draft submitted from this item offers
 * Approve next: inReview says the plan is in review and the developer may
 * approve it now. Approve takes no note here; the plan view's box takes one.
 * Both are Gates the person takes in the app, never the First mate (ADR 0011).
 */
export function SubmitItem({ plan, inReview, oneStep = false, onOpen, onSubmit, onApprove }: Props) {
  const approves = inReview || oneStep;
  const { busy, error, run } = useAction();
  const [kind, why] = inReview
    ? ["Review", "submitted; under Self-approval you approve it"]
    : oneStep
      ? ["Approve", "Grill finished, plan.md valid; Approve submits it too"]
      : ["Submit", "Grill finished, plan.md valid"];
  return (
    <div className="mb-1 flex flex-wrap items-center gap-1.5 rounded-sm bg-card pr-2.5" role="group" aria-label={`${approves ? "Approve" : "Submit"} ${plan.short_id}`}>
      <Line id={plan.short_id} kind={kind} onOpen={onOpen} className="w-auto flex-1">
        <span>
          {plan.title} · {why}
        </span>
      </Line>
      <Button variant="default" disabled={busy} onClick={() => void run(() => (approves ? onApprove : onSubmit)(plan.short_id))}>
        {approves ? "Approve" : "Submit"}
      </Button>
      {error && <ErrorMessage message={error} className="mb-2 ml-21 basis-full text-xs" />}
    </div>
  );
}
