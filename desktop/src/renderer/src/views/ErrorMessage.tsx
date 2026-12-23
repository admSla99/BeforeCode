import { cn } from "@/lib/utils";

/** ErrorMessage shows bfc's own error text; the app keeps running. */
export function ErrorMessage({ message, className }: { message: string; className?: string }) {
  return (
    <div role="alert" className={cn("rounded-md bg-destructive-background px-3 py-2 whitespace-pre-wrap text-destructive", className)}>
      {message}
    </div>
  );
}
