import type { SyncResult } from "@shared/types";

/**
 * syncText is the status line of the last sync: "synced 5 s ago", or the
 * error, which never stops reading (AC-8).
 */
export function syncText(r: SyncResult | null, now: Date = new Date()): string {
  if (!r) return "";
  if (!r.ok) return `sync failed: ${r.error}`;
  const s = Math.max(0, Math.round((now.getTime() - new Date(r.at).getTime()) / 1000));
  if (s < 60) return `synced ${s} s ago`;
  return `synced ${Math.floor(s / 60)} min ago`;
}
