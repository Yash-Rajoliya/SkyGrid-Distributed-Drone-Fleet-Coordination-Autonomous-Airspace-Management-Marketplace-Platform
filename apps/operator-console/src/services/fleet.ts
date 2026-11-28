
import { encodeQuery, request } from "./api";
import type { Drone } from "../types/drone";
import type { FleetSummary, RegionalHealth } from "../types/fleet";

export const fleetService = {
  list(regionId: string, signal?: AbortSignal) {
    return request<Drone[]>(`/regions/${encodeURIComponent(regionId)}/drones`, { signal });
  },
  summary(regionId: string, signal?: AbortSignal) {
    return request<FleetSummary>(
      `/regions/${encodeURIComponent(regionId)}/fleet/summary`,
      { signal }
    );
  },
  regionalHealth(regionId: string, signal?: AbortSignal) {
    return request<RegionalHealth[]>(
      `/regions/${encodeURIComponent(regionId)}/health${encodeQuery({})}`,
      { signal }
    );
  },
  getDrone(regionId: string, droneId: string, signal?: AbortSignal) {
    return request<Drone>(
      `/regions/${encodeURIComponent(regionId)}/drones/${encodeURIComponent(droneId)}`,
      { signal }
    );
  }
};
