import { useEffect, useRef, useState, type KeyboardEvent, type RefObject } from "react";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/action";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  /** Whether a turn of the First mate runs, and how many messages wait for theirs. */
  working: boolean;
  waiting: number;
  onSend: (text: string) => Promise<void>;
  onStop: () => Promise<void>;
  /** Whether nothing else is to do when the box comes, so that it takes the focus. */
  first?: boolean;
  /** Gets the text box, to give it the focus. */
  box: RefObject<HTMLTextAreaElement | null>;
}

const icon = { width: 13, height: 13, viewBox: "0 0 13 13", fill: "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round", strokeLinejoin: "round", "aria-hidden": true } as const;

/**
 * MessageBox is the text box to the First mate at the bottom of every page.
 * Enter sends the text exactly as it was typed, because bfc keeps it as the
 * developer's words (ADR 0049), and Shift+Enter breaks the line. While a turn
 * runs, a line says so and Stop takes the place of Send; Enter still sends, and
 * that message goes next.
 */
export function MessageBox({ working, waiting, onSend, onStop, first = false, box }: Props) {
  const [text, setText] = useState("");
  const { error, run } = useAction();
  const start = useRef(first);
  useEffect(() => {
    if (start.current) box.current?.focus();
  }, [box]);

  function send() {
    if (!text.trim()) return;
    setText("");
    box.current?.focus();
    void run(async () => {
      try {
        await onSend(text);
      } catch (e) {
        setText((typed) => typed || text);
        throw e;
      }
    });
  }

  /** stop leaves the focus in the text box, because the button goes when the turn ends. */
  function stop() {
    box.current?.focus();
    void run(onStop);
  }

  function keyDown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      send();
    }
  }

  return (
    // The gutter is that of the scroll bar above, so that both line up.
    <section aria-label="First mate" className="flex-none overflow-y-hidden [scrollbar-gutter:stable]">
      <div className="mx-auto flex max-w-2xl flex-col gap-2 px-7 pt-2 pb-5">
        <p role="status" className="flex items-center gap-2 px-1 text-muted-foreground empty:hidden">
          {working && (
            <>
              <svg className="animate-spin text-foreground" width="14" height="14" viewBox="0 0 24 24" fill="none" strokeWidth="3" strokeLinecap="round" stroke="currentColor" aria-hidden="true">
                <circle cx="12" cy="12" r="10" opacity=".2" />
                <path d="M12 2a10 10 0 0 1 10 10" />
              </svg>
              <span>
                First mate is working…
                {waiting > 0 && (waiting === 1 ? " 1 message waits." : ` ${waiting} messages wait.`)}
              </span>
            </>
          )}
        </p>
        {error && <ErrorMessage message={error} />}
        <div className="flex items-end gap-2 rounded-2xl border bg-card py-1.5 pr-1.5 pl-4 focus-within:border-foreground">
          <textarea
            ref={box}
            className="field-sizing-content max-h-40 min-h-7 flex-1 resize-none py-1 outline-none placeholder:text-muted-foreground"
            rows={1}
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={keyDown}
            placeholder="Tell the First mate what you want"
            aria-label="Message to the First mate"
          />
          {working ? (
            <Button key="stop" variant="default" size="icon" aria-label="Stop the First mate" title="Stop" onClick={stop}>
              <svg {...icon}>
                <rect x="3" y="3" width="7" height="7" rx="1.5" fill="currentColor" stroke="none" />
              </svg>
            </Button>
          ) : (
            <Button key="send" variant="default" size="icon" aria-label="Send" disabled={!text.trim()} onClick={send}>
              <svg {...icon}>
                <path d="M6.5 11.5v-10M2.5 5.5l4-4 4 4" />
              </svg>
            </Button>
          )}
        </div>
      </div>
    </section>
  );
}
