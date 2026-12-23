import type { BfcStatus } from "@shared/types";

/** BfcVersion shows the version of bfc, or that it was not found and where to get it. */
export function BfcVersion({ status }: { status: BfcStatus | null }) {
  if (!status) return <span className="text-muted-foreground">Looking for bfc…</span>;
  if (status.found) return <span className="whitespace-nowrap text-muted-foreground">bfc {status.version}</span>;
  return (
    <span className="text-destructive" role="alert">
      {status.error} Install it as the{" "}
      <a href={status.installURL} target="_blank" rel="noreferrer">
        BeforeCode README
      </a>{" "}
      says, then restart the app.
    </span>
  );
}
