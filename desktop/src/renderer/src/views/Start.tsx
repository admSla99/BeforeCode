import type { ReactNode } from "react";

/** Start is the window without a plan to show: what is missing and the one thing to do about it. */
export function Start({ title, children, action }: { title: string; children: ReactNode; action?: ReactNode }) {
  return (
    <section aria-label={title} className="m-auto flex max-w-md flex-col items-center gap-2 p-8 text-center">
      <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
      <div className="mb-3 text-base text-muted-foreground">{children}</div>
      {action}
    </section>
  );
}
