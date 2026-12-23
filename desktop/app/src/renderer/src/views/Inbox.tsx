import type { ReactNode } from "react";
import type { Decide } from "@/lib/decide";
import type { InboxData, InboxTask } from "@shared/types";
import { FirstmateBox, type FirstmateProps } from "./FirstmateBox";
import { Line } from "./Line";
import { QuestionItem } from "./QuestionItem";
import { SubmitItem } from "./SubmitItem";

function Section({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <section className="mb-5" aria-labelledby={id}>
      <h2 id={id} className="mb-1.5 border-b pb-2 font-semibold text-muted-foreground">
        {title}
      </h2>
      {children}
    </section>
  );
}

interface Props {
  inbox: InboxData;
  onOpen: (id: string) => void;
  /** The First mate's text box and its last exchange. */
  firstmate?: FirstmateProps;
  /** Records answers and takes Submit and Approve (#265); without it the Inbox only lists. */
  decide?: Decide;
}

/** Inbox is what waits on the developer and what goes on, as bfc inbox --json says. */
export function Inbox({ inbox, onOpen, firstmate, decide }: Props) {
  // A draft submitted from its Submit item stays that item while it is in
  // review and the developer may approve it (Self-approval): it then offers
  // Approve, instead of moving to a Review line.
  const submitted = decide ? inbox.reviews.filter((r) => decide.submitted.includes(r.short_id)) : [];
  const reviews = inbox.reviews.filter((r) => !submitted.includes(r));
  const waiting = inbox.findings.length + inbox.reviews.length + inbox.submits.length + inbox.merges.length + inbox.questions.length;
  const { yours, ready, paused, alone } = inbox.work;

  function holder(task: InboxTask): string {
    const p = task.holder;
    const name = p && p.email.toLowerCase() === inbox.identity.email.toLowerCase() ? "you" : p?.name || p?.email || "";
    return name + (task.agent ? ` (${task.agent})` : "");
  }

  return (
    <>
      {firstmate && <FirstmateBox {...firstmate} />}
      <Section id="ready-for-you" title={`Ready for you (${waiting || "nothing ready"})`}>
        {inbox.findings.map((f, i) => (
          <Line key={i} id={f.short_id} kind="Finding" onOpen={onOpen}>
            <span>
              PR #{f.pr} · {f.criterion ? `${f.criterion} is not met` : `out of scope: ${f.out_of_scope}`} · {f.title}
            </span>
          </Line>
        ))}
        {reviews.map((r) => (
          <Line key={r.short_id} id={r.short_id} kind="Review" onOpen={onOpen}>
            <span>{r.title}</span>
          </Line>
        ))}
        {inbox.submits.map((p) =>
          decide ? (
            <SubmitItem key={p.short_id} plan={p} inReview={false} oneStep={p.approve} onOpen={onOpen} onSubmit={decide.submit} onApprove={decide.approve} />
          ) : (
            <Line key={p.short_id} id={p.short_id} kind="Submit" onOpen={onOpen}>
              <span>{p.title}</span>
            </Line>
          ),
        )}
        {decide && submitted.map((p) => <SubmitItem key={p.short_id} plan={p} inReview onOpen={onOpen} onSubmit={decide.submit} onApprove={decide.approve} />)}
        {inbox.merges.map((m, i) => (
          <Line key={i} id={m.short_id} kind="Merge" onOpen={onOpen}>
            <span>
              PR #{m.pr} · {m.title}
            </span>
          </Line>
        ))}
        {inbox.questions.map((q) =>
          decide ? (
            <QuestionItem key={q.id} question={q} onOpen={onOpen} onAnswer={decide.answer} onSkip={decide.skip} />
          ) : (
            <Line key={q.id} id={q.short_id} kind="Question" onOpen={onOpen}>
              <span>
                {q.body.split("\n")[0]} · {q.title}
              </span>
            </Line>
          ),
        )}
      </Section>
      <Section id="your-work" title={`Your work (${yours.length || "nothing claimed"})`}>
        {yours.map((p) => (
          <div key={p.short_id}>
            <Line id={p.short_id} onOpen={onOpen}>
              <strong>{p.title}</strong>
              <span className="text-muted-foreground">
                {p.labels.join(" · ")} · {p.state}
              </span>
            </Line>
            <div className="mt-1 mb-3 ml-4.5 border-l-2 pl-3">
              {p.done.length > 0 && (
                <p className="mx-2.5 my-2 text-muted-foreground">
                  Done ({p.done.length}) · {p.done[0].text}
                </p>
              )}
              {p.now.length > 0 && <p className="mx-2.5 my-2 font-semibold">Now</p>}
              {p.now.map((task) => (
                <Line key={task.id} id={p.short_id} label={task.id} onOpen={onOpen}>
                  <span>{task.text}</span>
                  <span className="text-muted-foreground">claimed · {holder(task)}</span>
                </Line>
              ))}
              {p.next.length > 0 && (
                <p className="mx-2.5 my-2 text-muted-foreground">
                  Next ({p.next.length}) · {p.next.map((t) => t.text).join(" → ")}
                </p>
              )}
            </div>
          </div>
        ))}
      </Section>
      <Section id="ready-for-agent" title={`Ready for an agent (${ready.length || "nothing ready"})`}>
        {ready.map((r, i) => (
          <Line key={i} id={r.short_id} onOpen={onOpen}>
            <span className="mono">{r.task.id}</span>
            <span>{r.task.text}</span>
          </Line>
        ))}
      </Section>
      <Section id="paused" title={`Paused (${paused.length || "nothing paused"})`}>
        {paused.map((p, i) => (
          <Line key={i} id={p.short_id} onOpen={onOpen}>
            <span className="mono">{p.task.id}</span>
            <span>
              {p.task.text} · by {holder(p.task)}
              {p.note && ` · ${p.note}`}
            </span>
          </Line>
        ))}
      </Section>
      {alone && <footer className="py-2 text-[13px] text-muted-foreground">Working alone</footer>}
    </>
  );
}
