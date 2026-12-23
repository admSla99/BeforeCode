import { useState, type KeyboardEvent } from "react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { errorText } from "@/lib/action";
import { working, type Exchange } from "@/lib/firstmate";
import { ErrorMessage } from "./ErrorMessage";

export interface FirstmateProps {
  exchanges: Exchange[];
  onSend: (text: string) => Promise<void>;
  onStop: () => Promise<void>;
}

/**
 * FirstmateBox is the First mate's text box: Enter sends, Shift+Enter breaks
 * the line. The box stays usable during a turn; a message sent then waits in
 * the queue of the app. Only the last exchange shows: the developer's message
 * and, when the turn ends, the reply under it; while it runs, only that it
 * works, never its text or tools.
 */
export function FirstmateBox({ exchanges, onSend, onStop }: FirstmateProps) {
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const last = exchanges.at(-1);
  const busy = working(exchanges);

  async function send() {
    const message = text.trim();
    if (!message) return;
    setText("");
    setError("");
    try {
      await onSend(message);
    } catch (e) {
      setText(message);
      setError(errorText(e));
    }
  }

  function keyDown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      void send();
    }
  }

  return (
    <section className="mb-5 flex flex-col gap-1.5" aria-label="First mate">
      <Textarea value={text} onChange={(e) => setText(e.target.value)} onKeyDown={keyDown} rows={2} placeholder="Tell the First mate what you want (Enter sends)" aria-label="Message to the First mate" />
      {error && <ErrorMessage message={error} />}
      {last && (
        <div className="flex flex-col gap-1 whitespace-pre-wrap">
          {last.message && <p className="rounded-md bg-primary/10 px-2.5 py-1.5">{last.message}</p>}
          {last.status === "answered" && (
            <p className="border-l-2 border-primary pl-2.5" aria-label="First mate's reply">
              {last.reply}
            </p>
          )}
          {last.status === "failed" && <ErrorMessage message={last.error} />}
          {last.status === "stopped" && <p className="text-muted-foreground">Stopped.</p>}
          {last.status === "queued" && !busy && <p className="text-muted-foreground">Waiting for its turn…</p>}
        </div>
      )}
      {busy && (
        <p className="flex items-center gap-2.5 text-muted-foreground" role="status">
          First mate is working… <Button onClick={() => void onStop()}>Stop</Button>
        </p>
      )}
      {!busy && last?.status === "queued" && (
        <span className="sr-only" role="status">
          Queued
        </span>
      )}
    </section>
  );
}
