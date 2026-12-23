import type { Bridge } from "@shared/api";
import type { UpdateBridge } from "@shared/update";

declare global {
  interface Window {
    bfc: Bridge;
    updates?: UpdateBridge;
  }
}
