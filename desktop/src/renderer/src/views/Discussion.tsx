import { useMemo } from "react";
import { Button } from "@/components/ui/button";
import { quoteBody, type ClaudeActions } from "@/lib/claude";
import { refLabel, threads } from "@/lib/threads";
import type { Message, Ref } from "@shared/types";
import { Composer } from "./Composer";
import { MessageItem, otherTurn } from "./MessageItem";

/** AskTarget is the part of the plan a Question to Claude is about, with the text selected there. */
export interface AskTarget {
  ref: string;
  quote: string;
}

interface Props {
  messages: Message[];
  refs: Ref[];
  /** The email of the developer, whose open Questions stand out. */
  viewer?: string;
  /** The part a comment is about, "" for the whole plan. */
  selectedRef?: string;
  onSelectRef?: (ref: string) => void;
  onRef: (ref: string) => void;
  onSend: (ref: string, body: string, to: string[]) => Promise<void>;
  onReply: (id: string, body: string, to: string[]) => Promise<void>;
  claude: ClaudeActions;
  askTarget?: AskTarget | null;
  onAskTarget?: (target: AskTarget | null) => void;
  onAskClaude: (ref: string, body: string) => Promise<void>;
}

/**
 * Discussion is the panel next to the plan: every Thread with its replies, and
 * a box to comment on the plan or on the selected part.
 */
export function Discussion({ messages, refs, viewer = "", selectedRef = "", onSelectRef = () => {}, onRef, onSend, onReply, claude, askTarget = null, onAskTarget = () => {}, onAskClaude }: Props) {
  const busy = otherTurn(claude);
  const tree = useMemo(() => threads(messages), [messages]);

  return (
    <section className="flex h-full min-h-0 flex-col" aria-label="Discussion">
      <h3 className="px-3.5 pt-3 pb-1.5 font-semibold">Discussion</h3>
      <div className="min-h-36 flex-1 overflow-y-auto px-3.5">
        {tree.length === 0 && <p className="text-muted-foreground">Discuss this plan with your team and ask Claude about any part of it.</p>}
        {tree.map((node) => (
          <div key={node.message.id} className="border-b last:border-b-0">
            <MessageItem node={node} refs={refs} viewer={viewer} onRef={onRef} onReply={onReply} claude={claude} />
          </div>
        ))}
      </div>
      {askTarget && (
        <div className="ask-claude border-t px-3.5 py-2.5" role="group" aria-label="Ask Claude">
          <div className="mb-1 text-xs">
            Ask Claude about <span className="mono">{askTarget.ref ? refLabel(askTarget.ref, refs) : "the whole plan"}</span>
            <Button size="sm" className="ml-1" aria-label="Cancel asking Claude" onClick={() => onAskTarget(null)}>
              ×
            </Button>
          </div>
          {askTarget.quote && <blockquote className="mt-1 mb-1.5 max-h-20 overflow-y-auto border-l-2 px-2 py-1 text-xs whitespace-pre-wrap text-muted-foreground">{askTarget.quote}</blockquote>}
          <Composer
            focus
            placeholder="Your question to Claude"
            submitLabel="Ask Claude"
            showAsk={false}
            disabledReason={busy}
            onSubmit={async (body) => {
              await onAskClaude(askTarget.ref, quoteBody(askTarget.quote, body));
              onAskTarget(null);
            }}
          />
        </div>
      )}
      <div className="border-t px-3.5 py-2.5">
        <Button className="mb-2 text-xs" disabled={!!busy} title={busy} onClick={() => onAskTarget({ ref: "", quote: "" })}>
          Ask Claude about the plan
        </Button>
        {selectedRef ? (
          <div className="mb-1 text-xs">
            On <span className="mono">{refLabel(selectedRef, refs)}</span>
            <Button size="sm" className="ml-1" aria-label="Comment on the whole plan" onClick={() => onSelectRef("")}>
              ×
            </Button>
          </div>
        ) : (
          <div className="mb-1 text-xs text-muted-foreground">On the whole plan</div>
        )}
        <Composer placeholder="Comment" onSubmit={(body, to) => onSend(selectedRef, body, to)} />
      </div>
    </section>
  );
}
