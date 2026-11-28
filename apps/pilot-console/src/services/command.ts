import { pilotRequest } from "./api";
import type { CommandRequestResult, PilotCommandRequest } from "../types/command";

function ensureIdempotencyKey(command: PilotCommandRequest): string {
  const existing = command.idempotencyKey?.trim();
  if (existing) return existing;
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return `${command.type}:${command.droneId}:${crypto.randomUUID()}`;
  }
  return `${command.type}:${command.droneId}:${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
}

export function formatCommandAck(res: CommandRequestResult | null | undefined): string {
  if (!res) {
    return "Request submitted. Verify authoritative aircraft state before relying on the result.";
  }
  const parts = [
    res.status ? `Status: ${res.status}` : "Request submitted",
    res.requestId ? `Ref: ${res.requestId}` : "",
    res.message ? res.message : "",
  ].filter(Boolean);
  return `${parts.join(" · ")}. Confirm state from authoritative telemetry.`;
}

export const pilotCommandService = {
  submit(command: PilotCommandRequest, signal?: AbortSignal) {
    const idempotencyKey = ensureIdempotencyKey(command);
    const payload: PilotCommandRequest = { ...command, idempotencyKey };
    return pilotRequest<CommandRequestResult>(
      `/regions/${encodeURIComponent(payload.regionId)}/drones/${encodeURIComponent(payload.droneId)}/command-requests`,
      {
        method: "POST",
        signal,
        headers: {
          "Idempotency-Key": idempotencyKey,
        },
        body: JSON.stringify(payload),
      },
    );
  },

  requestTakeover(command: PilotCommandRequest, signal?: AbortSignal) {
    if (command.type !== "request_takeover") {
      throw new Error("Takeover endpoint requires a takeover request.");
    }
    const idempotencyKey = ensureIdempotencyKey(command);
    const payload: PilotCommandRequest = { ...command, idempotencyKey };
    return pilotRequest<CommandRequestResult>(
      `/regions/${encodeURIComponent(payload.regionId)}/drones/${encodeURIComponent(payload.droneId)}/takeover-requests`,
      {
        method: "POST",
        signal,
        headers: { "Idempotency-Key": idempotencyKey },
        body: JSON.stringify(payload),
      },
    );
  },

  requestEmergencyAction(command: PilotCommandRequest, signal?: AbortSignal) {
    if (command.type !== "request_emergency_action") {
      throw new Error("Emergency endpoint requires an emergency-action request.");
    }
    const idempotencyKey = ensureIdempotencyKey(command);
    const payload: PilotCommandRequest = { ...command, idempotencyKey };
    return pilotRequest<CommandRequestResult>(
      `/regions/${encodeURIComponent(payload.regionId)}/drones/${encodeURIComponent(payload.droneId)}/emergency-requests`,
      {
        method: "POST",
        signal,
        headers: { "Idempotency-Key": idempotencyKey },
        body: JSON.stringify(payload),
      },
    );
  },
};