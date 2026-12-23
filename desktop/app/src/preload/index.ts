// The preload script: it gives the window the typed calls and events of
// src/shared/api.ts and update.ts and nothing else of Electron or Node.
import { contextBridge, ipcRenderer, type IpcRendererEvent } from "electron";
import { callChannel, callNames, eventChannel, eventNames, type Bridge, type EventName } from "@shared/api";
import { updateChannel, updateEvent, type UpdateBridge, type UpdateState } from "@shared/update";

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

const updates: UpdateBridge = {
  Update: () => ipcRenderer.invoke(updateChannel("Update")),
  InstallUpdate: () => ipcRenderer.invoke(updateChannel("InstallUpdate")),
  RestartToUpdate: () => ipcRenderer.invoke(updateChannel("RestartToUpdate")),
  on: (listener) => {
    const receive = (_event: IpcRendererEvent, state: UpdateState) => listener(state);
    ipcRenderer.on(updateEvent, receive);
    return () => void ipcRenderer.off(updateEvent, receive);
  },
};
contextBridge.exposeInMainWorld("updates", updates);
