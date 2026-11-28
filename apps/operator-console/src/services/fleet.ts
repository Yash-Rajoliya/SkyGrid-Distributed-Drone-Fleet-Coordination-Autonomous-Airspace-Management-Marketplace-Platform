import { encodeQuery, extractList, request } from "./api";
import type { Drone } from "../types/drone";
import type { FleetSummary, RegionalHealth } from "../types/fleet";

export interface PaginationParams {
  limit?: number;
  offset?: number;
  cursor?: string;
}

export const fleetService = {
  async list(
    regionId: string,
    signal?: AbortSignal,
    pagination?: PaginationParams,
  ): Promise<Drone[]> {
    const query = encodeQuery({
      limit: pagination?.limit,
      offset: pagination?.offset,
      cursor: pagination?.cursor,
    });
    const raw = await request<Drone[] | { items?: Drone[]; drones?: Drone[] }>(
      `/regions/${encodeURIComponent(regionId)}/drones${query}`,
      { signal },
    );
    return extractList<Drone>(raw, ["items", "drones", "data"]);
  },

  summary(regionId: string, signal?: AbortSignal) {
    return request<FleetSummary>(
      `/regions/${encodeURIComponent(regionId)}/fleet/summary`,
      { signal },
    );
  },

  async regionalHealth(
    regionId: string,
    signal?: AbortSignal,
  ): Promise<RegionalHealth[]> {
    const raw = await request<RegionalHealth[] | { items?: RegionalHealth[] }>(
      `/regions/${encodeURIComponent(regionId)}/health${encodeQuery({})}`,
      { signal },
    );
    return extractList<RegionalHealth>(raw, ["items", "health", "data"]);
  },

  getDrone(regionId: string, droneId: string, signal?: AbortSignal) {
    return request<Drone>(
      `/regions/${encodeURIComponent(regionId)}/drones/${encodeURIComponent(droneId)}`,
      { signal },
    );
  },
};