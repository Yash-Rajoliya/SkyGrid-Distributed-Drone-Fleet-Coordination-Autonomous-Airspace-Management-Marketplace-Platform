
import { request } from "./api";
import type { AutonomyMode } from "../types/drone";

export interface AutonomyState {
  droneId: string;
  mode: AutonomyMode;
  takeoverActive: boolean;
  emergencyActive: boolean;
  changedAt: string;
  changedBy: string;
}

export const autonomyService = {
  state(regionId: string, droneId: string, signal?: AbortSignal) {
    return request<AutonomyState>(
      `/regions/${encodeURIComponent(regionId)}/drones/${encodeURIComponent(droneId)}/autonomy`,
      { signal }
    );
  },

  // A request only. Server-side policy and safety engines must make the decision.
  requestModeChange(regionId: string, droneId: string, mode: AutonomyMode, reason: string) {
    return request<{ requestId: string; status: string }>(
      `/regions/${encodeURIComponent(regionId)}/drones/${encodeURIComponent(droneId)}/autonomy-requests`,
      { method: "POST", body: JSON.stringify({ mode, reason }) }
    );
  },

  requestHumanTakeover(regionId: string, droneId: string, reason: string) {
    return request<{ requestId: string; status: string }>(
      `/regions/${encodeURIComponent(regionId)}/drones/${encodeURIComponent(droneId)}/takeover-requests`,
      { method: "POST", body: JSON.stringify({ reason }) }
    );
  }
};
