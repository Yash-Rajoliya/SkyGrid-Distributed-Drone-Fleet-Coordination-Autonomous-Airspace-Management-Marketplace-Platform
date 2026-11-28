import { encodeQuery, extractList, request } from "./api";
import type { TelemetryEvent, TelemetrySnapshot } from "../types/telemetry";

export const telemetryService = {
  snapshot(regionId: string, signal?: AbortSignal) {
    return request<TelemetrySnapshot>(
      `/regions/${encodeURIComponent(regionId)}/telemetry/snapshot`,
      { signal },
    );
  },

  async recent(
    regionId: string,
    limit = 100,
    signal?: AbortSignal,
    offset?: number,
  ): Promise<TelemetryEvent[]> {
    const safeLimit = Math.max(1, Math.min(500, Math.floor(limit)));
    const safeOffset =
      typeof offset === "number" && Number.isFinite(offset) && offset >= 0
        ? Math.floor(offset)
        : undefined;
    const query = encodeQuery({ limit: safeLimit, offset: safeOffset });
    const raw = await request<TelemetryEvent[] | { events?: TelemetryEvent[]; items?: TelemetryEvent[] }>(
      `/regions/${encodeURIComponent(regionId)}/telemetry/recent${query}`,
      { signal },
    );
    return extractList<TelemetryEvent>(raw, ["events", "items", "data"]);
  },
};