// The main process of the BeforeCode Desktop app: it reviews plans by running
// bfc with --json (ADR 0027, 0052).
import { join } from "node:path";
import { app, protocol } from "electron";
import { scheme, serve } from "./assets";
import { createWindow } from "./window";

protocol.registerSchemesAsPrivileged([{ scheme, privileges: { standard: true, secure: true } }]);

app.on("window-all-closed", () => app.quit());

void app.whenReady().then(() => {
  protocol.handle(scheme, (request) => serve(join(import.meta.dirname, "../renderer"), request.url));
  createWindow();
});
