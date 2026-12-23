// The update of the app (plan bfc-efwv). The Wails app has none, so it is not
// among the calls and events of api.ts, which are those of its service: the
// window reaches it through window.updates.

/**
 * UpdateState is where an update of the app is: "available" shows the button,
 * "ready" waits for a click because turns run. error says why the last check
 * or update failed, and the installed version stays.
 */
export interface UpdateState {
  phase: "none" | "available" | "downloading" | "ready" | "restarting";
  version: string;
  percent: number;
  error: string;
  /** What the restart would end, by name. */
  running: string[];
  releaseURL: string;
}

/** UpdateCalls are the calls of the window. None takes an argument or rejects: a failure is in the state. */
export interface UpdateCalls {
  /** What the window shows now. */
  Update(): Promise<UpdateState>;
  /** Downloads the new version and restarts into it. */
  InstallUpdate(): Promise<void>;
  /** Restarts into the downloaded version, ending the turns that were named. */
  RestartToUpdate(): Promise<void>;
}

export const updateCallNames: readonly (keyof UpdateCalls)[] = ["Update", "InstallUpdate", "RestartToUpdate"];

export const updateChannel = (name: keyof UpdateCalls) => `update:${name}`;
/** The IPC channel that tells the window a new state. */
export const updateEvent = "update:state";

/** UpdateBridge is what the preload script puts on window.updates. */
export interface UpdateBridge extends UpdateCalls {
  /** on calls listener for each new state; the result ends that. */
  on(listener: (state: UpdateState) => void): () => void;
}
