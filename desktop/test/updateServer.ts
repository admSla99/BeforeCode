// A release on a local server for electron-updater, and what it needs of
// Electron in place of the real one: the app, and the network.
import { createHash } from "node:crypto";
import { createServer, request, type ClientRequest, type IncomingMessage } from "node:http";
import type { AddressInfo } from "node:net";
import { join } from "node:path";
import { configureRequestOptions, configureRequestUrl, HttpExecutor, type DownloadOptions } from "builder-util-runtime";
import electronUpdater from "electron-updater";
import type { AppAdapter } from "electron-updater/out/AppAdapter";
import { onTestFinished } from "vitest";
import { tempDir, write } from "./fake";

/** NodeExecutor is the executor of electron-updater on node:http instead of Electron's net. */
class NodeExecutor extends HttpExecutor<ClientRequest> {
  createRequest(options: object, callback: (response: IncomingMessage) => void): ClientRequest {
    return request(options, callback);
  }

  async download(url: URL, destination: string, options: DownloadOptions): Promise<string> {
    return await options.cancellationToken.createPromise<string>((resolve, reject, onCancel) => {
      const requestOptions = { headers: options.headers ?? undefined };
      configureRequestUrl(url, requestOptions);
      configureRequestOptions(requestOptions);
      this.doDownload(requestOptions, { destination, options, onCancel, callback: (error) => (error ? reject(error) : resolve(destination)), responseHandler: null }, 0);
    });
  }
}

const sha512 = (data: Buffer) => createHash("sha512").update(data).digest("base64");

/** Release is what the local server serves. A test changes it. */
export interface Release {
  version: string;
  installer: Buffer;
  /** The checksum the server names; the installer's own when "". */
  checksum: string;
  /** Answers every request with 500. */
  down: boolean;
  /** The paths asked for. */
  requests: string[];
}

/** serveRelease serves latest*.yml and the installer of a release until the test ends. */
export async function serveRelease(): Promise<{ release: Release; url: string }> {
  const release: Release = { version: "2.0.0", installer: Buffer.alloc(3 * 1024 * 1024, "bfc"), checksum: "", down: false, requests: [] };
  const server = createServer((req, res) => {
    const path = new URL(req.url!, "http://localhost").pathname;
    release.requests.push(path);
    const name = `BeforeCode-${release.version}.exe`;
    if (release.down) return void res.writeHead(500).end();
    if (/^\/latest(-linux|-mac)?\.yml$/.test(path)) {
      const sum = release.checksum || sha512(release.installer);
      return void res.end(`version: ${release.version}\nfiles:\n  - url: ${name}\n    sha512: ${sum}\n    size: ${release.installer.length}\npath: ${name}\nsha512: ${sum}\nreleaseDate: '2026-12-23T00:00:00.000Z'\n`);
    }
    if (path === `/${name}`) return void res.writeHead(200, { "content-length": release.installer.length }).end(release.installer);
    res.writeHead(404).end();
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  onTestFinished(
    () =>
      new Promise<void>((resolve) => {
        server.closeAllConnections();
        server.close(() => resolve());
      }),
  );
  return { release, url: `http://127.0.0.1:${(server.address() as AddressInfo).port}` };
}

/** newUpdater is the updater of an app of version that reads its releases from url. */
export function newUpdater(url: string, version = "1.0.0") {
  const dir = tempDir();
  write(dir, { "app-update.yml": `provider: generic\nurl: ${url}\nupdaterCacheDirName: bfc-test\n` });
  const app: AppAdapter = {
    version,
    name: "bfc-test",
    isPackaged: true,
    appUpdateConfigPath: join(dir, "app-update.yml"),
    userDataPath: dir,
    baseCachePath: dir,
    whenReady: async () => {},
    relaunch: () => {},
    quit: () => {},
    onQuit: () => {},
  };
  const updater = new electronUpdater.NsisUpdater(null, app);
  Object.assign(updater, { httpExecutor: new NodeExecutor() });
  updater.logger = null;
  return updater;
}
