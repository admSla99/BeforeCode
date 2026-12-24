// Textarea of shadcn/ui (new-york, https://ui.shadcn.com, MIT).
import type * as React from "react";
import { cn } from "@/lib/utils";

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
        "w-full resize-y rounded-lg border border-input bg-card px-2 py-1.5 outline-none placeholder:text-muted-foreground focus-visible:border-foreground disabled:opacity-50",
        className,
      )}
      {...props}
    />
  );
}

export { Textarea };
