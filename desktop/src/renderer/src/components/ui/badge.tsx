// Badge of shadcn/ui (new-york, https://ui.shadcn.com, MIT), with the colors
// of the states of this app.
import type * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const badgeVariants = cva("inline-flex w-fit shrink-0 items-center rounded-full border px-2 text-xs whitespace-nowrap", {
  variants: {
    variant: {
      default: "border-primary bg-primary font-semibold text-primary-foreground",
      outline: "text-foreground",
      primary: "border-primary text-primary",
      success: "border-success text-success",
      warning: "border-warning text-warning",
      muted: "text-muted-foreground",
    },
  },
  defaultVariants: { variant: "outline" },
});

function Badge({ className, variant, ...props }: React.ComponentProps<"span"> & VariantProps<typeof badgeVariants>) {
  return <span data-slot="badge" className={cn(badgeVariants({ variant }), className)} {...props} />;
}

export { Badge, badgeVariants };
