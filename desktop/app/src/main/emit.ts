import type { EventName, Events } from "@shared/api";

/** Emit tells the window an event. */
export type Emit = <K extends EventName>(name: K, data: Events[K]) => void;
