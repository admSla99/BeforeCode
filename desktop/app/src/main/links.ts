/**
 * isExternal says whether a link may open in the system browser: only http,
 * https and mailto, so that a link in a plan starts nothing else.
 */
export function isExternal(url: string): boolean {
  try {
    return ["http:", "https:", "mailto:"].includes(new URL(url).protocol);
  } catch {
    return false;
  }
}
