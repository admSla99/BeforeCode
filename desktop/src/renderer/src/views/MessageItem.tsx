import { useMemo, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { ClaudeActions } from "@/lib/claude";
import { render } from "@/lib/markdown";
import { ago, questionStatus, refLabel, refState, type Node } from "@/lib/threads";
import { cn } from "@/lib/utils";
import type { Ref } from "@shared/types";
import { Composer } from "./Composer";

interface Props {
  node: Node;
  refs: Ref[];
  /** The email of the developer. */
  viewer?: string;
  onRef: (ref: string) => void;
  onReply: (id: string, body: string, to: string[]) => Promise<void>;
  claude: ClaudeActions;
}

/** otherTurn says why Claude cannot be asked now, "" when it can. */
export const otherTurn = (claude: ClaudeActions) => (claude.turn?.status === "running" ? "Claude is answering another Question on this plan." : "");

/** MessageItem shows one Message and, nested, the replies to it. */
export function MessageItem({ node, refs, viewer = "", onRef, onReply, claude }: Props) {
  const m = node.message;
  const status = questionStatus(m);
  const mine = status === "open" && !!viewer && m.to.some((to) => to.toLowerCase() === viewer.toLowerCase());
  const refShown = refState(m.ref, refs);
  const [replying, setReplying] = useState(false);
  const [askingAgain, setAskingAgain] = useState(false);
  const turn = claude.turn?.question === m.id ? claude.turn : null;
  const busy = otherTurn(claude);
  const body = useMemo(() => ({ __html: render(m.body).html }), [m.body]);

  return (
    <div className="message pt-2 pb-1" data-id={m.id}>
      <div className="head flex flex-wrap items-baseline gap-2 text-xs">
        <strong>{m.agent ? `AI · ${m.agent}` : m.author.name || m.author.email}</strong>
        <span className="text-muted-foreground" title={m.at}>
          {ago(m.at)}
        </span>
        {m.to.length > 0 && <span className="text-muted-foreground">to {m.to.join(", ")}</span>}
        {status && (
          <Badge variant={mine ? "warning" : "muted"} className={`status-${status}`}>
            {mine ? "waits for you" : status}
          </Badge>
        )}
      </div>
      {m.ref && (
        <Button
          size="sm"
          className={cn("mono my-1 h-auto max-w-full rounded-md text-left text-xs whitespace-normal", refShown === "stale" && "line-through")}
          disabled={refShown !== "current"}
          title={refShown === "stale" ? "This part is no longer in the plan" : "Show in the document"}
          onClick={() => onRef(m.ref)}
        >
          {refLabel(m.ref, refs)}
          {refShown === "stale" && " (stale)"}
        </Button>
      )}
      <div className="body markdown" dangerouslySetInnerHTML={body} />
      {m.options.length > 0 && (
        <ul className="my-1 list-disc pl-4.5 text-sm">
          {m.options.map((option, i) => (
            <li key={i} className={cn(option === m.recommended && "recommended font-semibold")}>
              {option}
              {option === m.recommended && <span className="text-xs text-muted-foreground"> recommended</span>}
            </li>
          ))}
        </ul>
      )}
      {m.skipped_by && <div className="text-xs text-muted-foreground">Skipped by {m.skipped_by.name || m.skipped_by.email}</div>}
      {turn?.status === "running" && (
        <div className="my-1.5 rounded-md bg-muted px-2 py-1.5 text-xs" role="status">
          <div className="font-semibold">Claude is answering…</div>
          {turn.text && <pre className="mono my-1 max-h-40 overflow-y-auto whitespace-pre-wrap">{turn.text}</pre>}
          <Button onClick={() => void claude.stop()}>Stop</Button>
        </div>
      )}
      {turn?.status === "failed" && (
        <div className="my-1.5 rounded-md bg-warning-background px-2 py-1.5 text-xs text-warning" role="alert">
          {turn.missingClaude ? (
            <>
              Claude Code is not installed.{" "}
              <a href={turn.installURL} target="_blank" rel="noreferrer">
                Install Claude Code
              </a>
              , then try again.
            </>
          ) : (
            turn.error
          )}{" "}
          <Button onClick={() => void claude.answer(m.id)}>Retry</Button>
        </div>
      )}
      <div className="flex flex-wrap gap-x-2.5">
        {!turn && m.to.includes("ai") && status === "open" && (
          <Button variant="link" size="text" disabled={!!busy} title={busy} onClick={() => void claude.answer(m.id)}>
            Answer with Claude
          </Button>
        )}
        {m.agent && !askingAgain && (
          <Button variant="link" size="text" disabled={!!busy} title={busy} onClick={() => setAskingAgain(true)}>
            Ask Claude again
          </Button>
        )}
        {!replying && (
          <Button variant="link" size="text" onClick={() => setReplying(true)}>
            Reply
          </Button>
        )}
      </div>
      {askingAgain && (
        <Composer
          placeholder="Ask Claude again"
          submitLabel="Ask Claude"
          showAsk={false}
          disabledReason={busy}
          onCancel={() => setAskingAgain(false)}
          onSubmit={async (text) => {
            await claude.askAgain(m.id, text);
            setAskingAgain(false);
          }}
        />
      )}
      {replying && (
        <Composer
          placeholder="Reply"
          submitLabel="Reply"
          onCancel={() => setReplying(false)}
          onSubmit={async (text, to) => {
            await onReply(m.id, text, to);
            setReplying(false);
          }}
        />
      )}
      {node.replies.length > 0 && (
        <div className="ml-3 border-l-2 pl-2.5">
          {node.replies.map((reply) => (
            <MessageItem key={reply.message.id} node={reply} refs={refs} viewer={viewer} onRef={onRef} onReply={onReply} claude={claude} />
          ))}
        </div>
      )}
    </div>
  );
}
