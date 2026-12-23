import { useState, type FormEvent } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/lib/action";
import type { InboxQuestion } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";
import { Line } from "./Line";

interface Props {
  question: InboxQuestion;
  onOpen: (id: string) => void;
  onAnswer: (id: string, body: string) => Promise<void>;
  onSkip: (id: string) => Promise<void>;
}

/**
 * QuestionItem is a Question to the developer, decided in the Inbox (#265):
 * each option is one click that records it, the recommended one marked and
 * none picked beforehand; a field takes an answer of their own. Skip shows
 * only on a Grill Question, the only kind bfc reply --skip takes. A Grill
 * Question says Grill, not its author: the agent asked it as the developer, so
 * its author is the developer themself.
 */
export function QuestionItem({ question, onOpen, onAnswer, onSkip }: Props) {
  const [text, setText] = useState("");
  const { busy, error, run } = useAction();
  const decide = (action: () => Promise<void>) =>
    void run(async () => {
      await action();
      setText("");
    });

  function own(e: FormEvent) {
    e.preventDefault();
    const body = text.trim();
    if (body) decide(() => onAnswer(question.id, body));
  }

  return (
    <div className="mb-1 rounded-sm bg-card pb-2" role="group" aria-label={`Question in ${question.short_id}`}>
      <Line id={question.short_id} kind="Question" onOpen={onOpen}>
        <span>
          {question.title} · {question.grill ? "Grill" : `from ${question.author.name || question.author.email}`}
        </span>
      </Line>
      <div className="mr-2.5 ml-21 flex flex-col gap-2">
        <p className="whitespace-pre-wrap">{question.body}</p>
        {question.options.length > 0 && (
          <div className="flex flex-wrap gap-1.5" role="group" aria-label="Choices">
            {question.options.map((option, i) => (
              <Button key={i} className="h-auto min-h-8 max-w-full py-1 text-left whitespace-normal" disabled={busy} onClick={() => decide(() => onAnswer(question.id, option))}>
                {option}
                {option === question.recommended && (
                  <Badge variant="primary" className="text-[11px]">
                    recommended
                  </Badge>
                )}
              </Button>
            ))}
          </div>
        )}
        <form className="flex gap-1.5" onSubmit={own}>
          <Input value={text} onChange={(e) => setText(e.target.value)} placeholder="Your own answer" aria-label="Your own answer" disabled={busy} />
          <Button type="submit" disabled={busy || !text.trim()}>
            Answer
          </Button>
          {question.grill && (
            <Button disabled={busy} onClick={() => decide(() => onSkip(question.id))}>
              Skip
            </Button>
          )}
        </form>
        {error && <ErrorMessage message={error} className="text-xs" />}
      </div>
    </div>
  );
}
