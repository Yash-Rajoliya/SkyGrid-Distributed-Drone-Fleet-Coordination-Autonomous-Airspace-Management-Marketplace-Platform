
import { request } from "./api";
import type { AirspaceZone, Conflict } from "../types/airspace";

export const airspaceService = {
  zones(regionId: string, signal?: AbortSignal) {
    return request<AirspaceZone[]>(
      `/regions/${encodeURIComponent(regionId)}/airspace/zones`,
      { signal }
    );
  },
  conflicts(regionId: string, signal?: AbortSignal) {
    return request<Conflict[]>(
      `/regions/${encodeURIComponent(regionId)}/conflicts`,
      { signal }
    );
  },
  conflict(regionId: string, conflictId: string, signal?: AbortSignal) {
    return request<Conflict>(
      `/regions/${encodeURIComponent(regionId)}/conflicts/${encodeURIComponent(conflictId)}`,
      { signal }
    );
  }
};
