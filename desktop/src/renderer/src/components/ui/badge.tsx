// Badge of shadcn/ui (new-york, https://ui.shadcn.com, MIT), with the
// variants of this app.
import type * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const badgeVariants = cva("inline-flex w-fit shrink-0 items-center rounded-md px-1.5 py-px text-xs whitespace-nowrap", {
  variants: {
    variant: {
      default: "bg-muted text-foreground",
      // What waits for the developer or failed, and nothing else.
      warning: "bg-warning-background font-semibold text-warning",
      muted: "bg-muted text-muted-foreground",
    },
  },
  defaultVariants: { variant: "default" },
});

function Badge({ className, variant, ...props }: React.ComponentProps<"span"> & VariantProps<typeof badgeVariants>) {
  return <span data-slot="badge" className={cn(badgeVariants({ variant }), className)} {...props} />;
}

export { Badge, badgeVariants };
