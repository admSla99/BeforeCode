// Button of shadcn/ui (new-york, https://ui.shadcn.com, MIT), with the
// variants and sizes this app uses.
import type * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex shrink-0 items-center justify-center gap-2 rounded-md text-sm whitespace-nowrap transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50",
  {
    variants: {
      variant: {
        default: "border border-primary bg-primary text-primary-foreground enabled:hover:bg-primary/90",
        outline: "border bg-card enabled:hover:bg-accent",
        ghost: "enabled:hover:bg-accent",
        link: "text-primary underline-offset-4 enabled:hover:underline",
      },
      size: {
        default: "h-8 px-3",
        sm: "h-6 px-2 text-xs",
        // As large as its text.
        text: "text-xs",
      },
    },
    defaultVariants: { variant: "outline", size: "default" },
  },
);

function Button({ className, variant, size, type = "button", ...props }: React.ComponentProps<"button"> & VariantProps<typeof buttonVariants>) {
  return <button data-slot="button" type={type} className={cn(buttonVariants({ variant, size }), className)} {...props} />;
}

export { Button, buttonVariants };
