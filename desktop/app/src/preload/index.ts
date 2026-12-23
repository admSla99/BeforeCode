// The preload script: it gives the window the typed calls and events of
// src/shared/api.ts and nothing else of Electron or Node.
import { contextBridge, ipcRenderer, type IpcRendererEvent } from "electron";
import { callChannel, callNames, eventChannel, eventNames, type Bridge, type EventName } from "@shared/api";

const bridge = {
  calls: Object.fromEntries(callNames.map((name) => [name, (...args: unknown[]) => ipcRenderer.invoke(callChannel(name), ...args)])),
  on: (name: EventName, listener: (data: unknown) => void) => {
    if (!eventNames.includes(name)) throw new Error(`no event ${String(name)}`);
    const receive = (_event: IpcRendererEvent, data: unknown) => listener(data);
    ipcRenderer.on(eventChannel(name), receive);
    return () => void ipcRenderer.off(eventChannel(name), receive);
  },
} as Bridge;

contextBridge.exposeInMainWorld("bfc", bridge);
