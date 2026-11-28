
import { missionRequest } from "./api";
import type {
  MissionDraftInput,
  MissionEvent,
  MissionRecord,
  MissionRequestResult
} from "../types/mission";

export const missionService = {
  list(regionId: string, signal?: AbortSignal) {
    return missionRequest<MissionRecord[]>(
      `/regions/${encodeURIComponent(regionId)}/missions`,
      { signal }
    );
  },

  get(regionId: string, missionId: string, signal?: AbortSignal) {
    return missionRequest<MissionRecord>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}`,
      { signal }
    );
  },

  create(input: MissionDraftInput) {
    return missionRequest<MissionRecord>(
      `/regions/${encodeURIComponent(input.regionId)}/missions`,
      {
        method: "POST",
        headers: { "Idempotency-Key": crypto.randomUUID() },
        body: JSON.stringify(input)
      }
    );
  },

  updateDraft(
    regionId: string,
    missionId: string,
    version: number,
    patch: Partial<MissionDraftInput>
  ) {
    return missionRequest<MissionRecord>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}`,
      {
        method: "PATCH",
        headers: { "If-Match": String(version) },
        body: JSON.stringify(patch)
      }
    );
  },

  requestValidation(regionId: string, missionId: string) {
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/validation-requests`,
      { method: "POST", body: JSON.stringify({}) }
    );
  },

  requestAssignment(regionId: string, missionId: string, droneIds: string[]) {
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/assignment-requests`,
      {
        method: "POST",
        headers: { "Idempotency-Key": crypto.randomUUID() },
        body: JSON.stringify({ droneIds })
      }
    );
  },

  requestAirspaceReservation(regionId: string, missionId: string) {
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/airspace-reservation-requests`,
      { method: "POST", body: JSON.stringify({}) }
    );
  },

  requestExecution(regionId: string, missionId: string) {
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/execution-requests`,
      { method: "POST", body: JSON.stringify({}) }
    );
  },

  timeline(regionId: string, missionId: string, signal?: AbortSignal) {
    return missionRequest<MissionEvent[]>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/timeline`,
      { signal }
    );
  },

  replay(regionId: string, missionId: string, from: string, to: string, signal?: AbortSignal) {
    const query = new URLSearchParams({ from, to }).toString();
    return missionRequest<MissionEvent[]>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/replay?${query}`,
      { signal }
    );
  }
};
