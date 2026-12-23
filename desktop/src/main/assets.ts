import { readFile } from "node:fs/promises";
import { extname, join, relative, isAbsolute } from "node:path";

// The window loads its own files through a scheme of the app, not file://,
// which would let it read any file.
export const scheme = "bfc-app";
export const appURL = `${scheme}://app/index.html`;

/**
 * The content security policy of the window: its own files only, no inline
 * script or style, no request, no form, no frame.
 */
export const policy = [
  "default-src 'none'",
  "script-src 'self'",
  "style-src 'self'",
  "img-src 'self'",
  "font-src 'self'",
  "base-uri 'none'",
  "form-action 'none'",
  "frame-ancestors 'none'",
].join("; ");

const types: Record<string, string> = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".png": "image/png",
  ".svg": "image/svg+xml",
  ".woff2": "font/woff2",
};

/** serve answers a request of the window with a file under root. */
export async function serve(root: string, url: string): Promise<Response> {
  const headers = { "Content-Security-Policy": policy, "X-Content-Type-Options": "nosniff" };
  const missing = () => new Response("not found", { status: 404, headers });
  try {
    const { host, pathname } = new URL(url);
    const file = join(root, decodeURIComponent(pathname));
    const inside = relative(root, file);
    const type = types[extname(file)];
    if (host !== "app" || inside.startsWith("..") || isAbsolute(inside) || !type) return missing();
    return new Response(new Uint8Array(await readFile(file)), { headers: { ...headers, "Content-Type": type } });
  } catch {
    return missing();
  }
}
