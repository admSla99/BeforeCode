// Button of shadcn/ui (new-york, https://ui.shadcn.com, MIT), with the
// variants and sizes this app uses.
import type * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex shrink-0 items-center justify-center gap-2 rounded-lg text-sm font-medium whitespace-nowrap transition-colors disabled:opacity-50",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground enabled:hover:bg-primary/85",
        outline: "bg-muted enabled:hover:bg-[image:linear-gradient(var(--accent),var(--accent))]",
        ghost: "enabled:hover:bg-accent",
        link: "font-normal text-muted-foreground underline-offset-3 enabled:hover:text-foreground enabled:hover:underline",
      },
      size: {
        default: "h-8 px-3",
        sm: "h-6 rounded-md px-2 text-xs",
        // A square for one icon, which needs an aria-label.
        icon: "size-7 rounded-full",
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
