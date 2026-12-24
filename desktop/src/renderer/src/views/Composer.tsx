import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { useAction } from "@/lib/action";
import { addressees } from "@/lib/threads";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  placeholder: string;
  submitLabel?: string;
  onSubmit: (body: string, to: string[]) => Promise<void>;
  onCancel?: () => void;
  showAsk?: boolean;
  disabledReason?: string;
  /** Whether the box takes the focus when it comes. */
  focus?: boolean;
}

/**
 * Composer writes a comment or a reply. An error from bfc is shown under the
 * box and the text stays.
 */
export function Composer({ placeholder, submitLabel = "Comment", onSubmit, onCancel, showAsk = true, disabledReason = "", focus = false }: Props) {
  const [body, setBody] = useState("");
  const [ask, setAsk] = useState("");
  const { busy, error, run } = useAction();

  function submit(e: FormEvent) {
    e.preventDefault();
    if (!body.trim() || busy) return;
    void run(async () => {
      await onSubmit(body, addressees(ask));
      setBody("");
      setAsk("");
    });
  }

  return (
    <form className="flex flex-col gap-1.5" onSubmit={submit}>
      <Textarea autoFocus={focus} value={body} onChange={(e) => setBody(e.target.value)} placeholder={placeholder} rows={2} aria-label={placeholder} />
      {showAsk && <Input className="h-7 text-xs" value={ask} onChange={(e) => setAsk(e.target.value)} placeholder="Ask (optional): email addresses" aria-label="Ask" />}
      {disabledReason && <div className="text-xs text-muted-foreground">{disabledReason}</div>}
      {error && <ErrorMessage message={error} className="text-xs" />}
      <div className="flex justify-end gap-1.5">
        {onCancel && <Button onClick={onCancel}>Cancel</Button>}
        <Button type="submit" variant="default" disabled={busy || !body.trim() || !!disabledReason}>
          {ask.trim() ? "Ask" : submitLabel}
        </Button>
      </div>
    </form>
  );
}
