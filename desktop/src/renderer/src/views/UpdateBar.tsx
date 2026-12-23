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
    <div role="region" aria-label="Update" className="flex flex-wrap items-center gap-3 border-b bg-card px-5 py-2">
      {phase === "available" && (
        <Button variant="default" onClick={onInstall}>
          Update to {version} and restart
        </Button>
      )}
      {phase === "downloading" && (
        <>
          <span>
            Downloading {version}… {percent} %
          </span>
          <progress aria-label="Download of the update" max={100} value={percent} />
        </>
      )}
      {phase === "ready" && (
        <>
          <span>
            {version} is downloaded. Restarting ends {running.join(", ")}. A runner goes on.
          </span>
          <Button variant="default" onClick={onRestart}>
            Restart now
          </Button>
        </>
      )}
      {phase === "restarting" && <span role="status">Restarting…</span>}
      {error && (
        <span className="text-destructive" role="alert">
          {error} The installed version stays.{" "}
          <a href={releaseURL} target="_blank" rel="noreferrer">
            Release page
          </a>
        </span>
      )}
    </div>
  );
}
