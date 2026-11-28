
import { request } from "./api";
import type { TelemetryEvent, TelemetrySnapshot } from "../types/telemetry";

export const telemetryService = {
  snapshot(regionId: string, signal?: AbortSignal) {
    return request<TelemetrySnapshot>(
      `/regions/${encodeURIComponent(regionId)}/telemetry/snapshot`,
      { signal }
    );
  },
  recent(regionId: string, limit = 100, signal?: AbortSignal) {
    const safeLimit = Math.max(1, Math.min(500, Math.floor(limit)));
    return request<TelemetryEvent[]>(
      `/regions/${encodeURIComponent(regionId)}/telemetry/recent?limit=${safeLimit}`,
      { signal }
    );
  }
};
