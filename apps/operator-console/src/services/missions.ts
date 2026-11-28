import { encodeQuery, extractList, request } from "./api";
import type { Mission } from "../types/mission";
import type { PaginationParams } from "./fleet";

export const missionService = {
  async list(
    regionId: string,
    signal?: AbortSignal,
    pagination?: PaginationParams,
  ): Promise<Mission[]> {
    const query = encodeQuery({
      limit: pagination?.limit,
      offset: pagination?.offset,
      cursor: pagination?.cursor,
    });
    const raw = await request<Mission[] | { items?: Mission[]; missions?: Mission[] }>(
      `/regions/${encodeURIComponent(regionId)}/missions${query}`,
      { signal },
    );
    return extractList<Mission>(raw, ["items", "missions", "data"]);
  },

  get(regionId: string, missionId: string, signal?: AbortSignal) {
    return request<Mission>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}`,
      { signal },
    );
  },

  create(
    regionId: string,
    input: Pick<Mission, "origin" | "destination" | "priority">,
  ) {
    return request<Mission>(`/regions/${encodeURIComponent(regionId)}/missions`, {
      method: "POST",
      body: JSON.stringify(input),
    });
  },

  requestCancellation(regionId: string, missionId: string, reason: string) {
    return request<{ requestId: string; status: string }>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/cancellation-requests`,
      { method: "POST", body: JSON.stringify({ reason }) },
    );
  },
};