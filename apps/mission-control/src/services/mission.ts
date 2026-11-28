import { missionRequest } from "./api";
import type {
  MissionDraftInput,
  MissionEvent,
  MissionRecord,
  MissionRequestResult,
} from "../types/mission";

function createIdempotencyKey(prefix: string): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return `${prefix}:${crypto.randomUUID()}`;
  }
  return `${prefix}:${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
}

export const missionService = {
  list(regionId: string, signal?: AbortSignal) {
    return missionRequest<MissionRecord[]>(
      `/regions/${encodeURIComponent(regionId)}/missions`,
      { signal },
    );
  },

  get(regionId: string, missionId: string, signal?: AbortSignal) {
    return missionRequest<MissionRecord>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}`,
      { signal },
    );
  },

  create(input: MissionDraftInput, idempotencyKey?: string) {
    const key = idempotencyKey?.trim() || createIdempotencyKey("mission-create");
    return missionRequest<MissionRecord>(
      `/regions/${encodeURIComponent(input.regionId)}/missions`,
      {
        method: "POST",
        headers: { "Idempotency-Key": key },
        body: JSON.stringify(input),
      },
    );
  },

  updateDraft(
    regionId: string,
    missionId: string,
    version: number,
    patch: Partial<MissionDraftInput>,
  ) {
    return missionRequest<MissionRecord>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}`,
      {
        method: "PATCH",
        headers: { "If-Match": String(version) },
        body: JSON.stringify(patch),
      },
    );
  },

  requestValidation(regionId: string, missionId: string, idempotencyKey?: string) {
    const key = idempotencyKey?.trim() || createIdempotencyKey("mission-validate");
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/validation-requests`,
      {
        method: "POST",
        headers: { "Idempotency-Key": key },
        body: JSON.stringify({}),
      },
    );
  },

  requestAssignment(
    regionId: string,
    missionId: string,
    droneIds: string[],
    idempotencyKey?: string,
  ) {
    const key = idempotencyKey?.trim() || createIdempotencyKey("mission-assign");
    const uniqueIds = [...new Set(droneIds.map(id => id.trim()).filter(Boolean))];
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/assignment-requests`,
      {
        method: "POST",
        headers: { "Idempotency-Key": key },
        body: JSON.stringify({ droneIds: uniqueIds }),
      },
    );
  },

  requestAirspaceReservation(regionId: string, missionId: string, idempotencyKey?: string) {
    const key = idempotencyKey?.trim() || createIdempotencyKey("mission-airspace");
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/airspace-reservation-requests`,
      {
        method: "POST",
        headers: { "Idempotency-Key": key },
        body: JSON.stringify({}),
      },
    );
  },

  requestExecution(regionId: string, missionId: string, idempotencyKey?: string) {
    const key = idempotencyKey?.trim() || createIdempotencyKey("mission-execute");
    return missionRequest<MissionRequestResult>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/execution-requests`,
      {
        method: "POST",
        headers: { "Idempotency-Key": key },
        body: JSON.stringify({}),
      },
    );
  },

  timeline(regionId: string, missionId: string, signal?: AbortSignal) {
    return missionRequest<MissionEvent[]>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/timeline`,
      { signal },
    );
  },

  replay(
    regionId: string,
    missionId: string,
    from: string,
    to: string,
    signal?: AbortSignal,
  ) {
    const query = new URLSearchParams({ from, to }).toString();
    return missionRequest<MissionEvent[]>(
      `/regions/${encodeURIComponent(regionId)}/missions/${encodeURIComponent(missionId)}/replay?${query}`,
      { signal },
    );
  },
};