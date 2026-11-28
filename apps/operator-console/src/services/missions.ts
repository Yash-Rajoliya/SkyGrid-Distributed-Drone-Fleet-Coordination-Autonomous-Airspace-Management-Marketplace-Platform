
import { request } from "./api";
import type { Mission } from "../types/mission";

export const missionService = {
  list(regionId: string, signal?: AbortSignal) {
    return request<Mission[]>(
      `/regions/${encodeURIComponent(regionId)}/missions`,
      { signal }
    );
  },
  get(regionId: string, missionId: string, signal?: AbortSignal) {
    return request<Mission>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}`,
      { signal }
    );
  },
  create(regionId: string, input: Pick<Mission, "origin" | "destination" | "priority">) {
    return request<Mission>(`/regions/${encodeURIComponent(regionId)}/missions`, {
      method: "POST",
      body: JSON.stringify(input)
    });
  },
  requestCancellation(regionId: string, missionId: string, reason: string) {
    return request<{ requestId: string; status: string }>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/cancellation-requests`,
      { method: "POST", body: JSON.stringify({ reason }) }
    );
  }
};
