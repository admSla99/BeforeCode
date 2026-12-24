import type { UpdateState } from "@shared/update";
import { Button } from "@/components/ui/button";

/**
 * UpdateBar offers a new version of the app, shows its download and names what
 * a restart would end. It shows nothing while there is nothing to say.
 */
export function UpdateBar({ update, onInstall, onRestart }: { update: UpdateState | null; onInstall: () => void; onRestart: () => void }) {
  if (!update || (update.phase === "none" && !update.error)) return null;
  const { phase, version, percent, error, running, releaseURL } = update;
  return (
    <div role="region" aria-label="Update" className="m-2.5 flex flex-col items-start gap-2 rounded-xl border bg-card p-3 text-xs wrap-anywhere">
      {phase === "available" && (
        <Button variant="default" className="h-7 max-w-full px-2.5" onClick={onInstall}>
          Update to {version} and restart
        </Button>
      )}
      {phase === "downloading" && (
        <>
          <span>
            Downloading {version}… {percent} %
          </span>
          <progress className="w-full accent-foreground" aria-label="Download of the update" max={100} value={percent} />
        </>
      )}
      {phase === "ready" && (
        <>
          <span>
            {version} is downloaded. Restarting ends {running.join(", ")}. A runner goes on.
          </span>
          <Button variant="default" className="h-7 max-w-full px-2.5" onClick={onRestart}>
            Restart now
          </Button>
        </>
      )}
      {phase === "restarting" && <span role="status">Restarting…</span>}
      {error && (
        <span className="text-warning" role="alert">
          {error} The installed version stays.{" "}
          <a href={releaseURL} target="_blank" rel="noreferrer">
            Release page
          </a>
        </span>
      )}
    </div>
  );
}
