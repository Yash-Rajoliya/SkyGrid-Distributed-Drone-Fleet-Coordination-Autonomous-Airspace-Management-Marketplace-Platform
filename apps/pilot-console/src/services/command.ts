
import { pilotRequest } from "./api";
import type { CommandRequestResult, PilotCommandRequest } from "../types/command";

export const pilotCommandService = {
  submit(command: PilotCommandRequest, signal?: AbortSignal) {
    return pilotRequest<CommandRequestResult>(
      `/regions/${encodeURIComponent(command.regionId)}/drones/${encodeURIComponent(command.droneId)}/command-requests`,
      {
        method: "POST",
        signal,
        headers: {
          "Idempotency-Key": command.idempotencyKey
        },
        body: JSON.stringify(command)
      }
    );
  },

  requestTakeover(command: PilotCommandRequest, signal?: AbortSignal) {
    if (command.type !== "request_takeover") {
      throw new Error("Takeover endpoint requires a takeover request.");
    }
    return pilotRequest<CommandRequestResult>(
      `/regions/${encodeURIComponent(command.regionId)}/drones/${encodeURIComponent(command.droneId)}/takeover-requests`,
      {
        method: "POST",
        signal,
        headers: { "Idempotency-Key": command.idempotencyKey },
        body: JSON.stringify(command)
      }
    );
  },

  requestEmergencyAction(command: PilotCommandRequest, signal?: AbortSignal) {
    if (command.type !== "request_emergency_action") {
      throw new Error("Emergency endpoint requires an emergency-action request.");
    }
    return pilotRequest<CommandRequestResult>(
      `/regions/${encodeURIComponent(command.regionId)}/drones/${encodeURIComponent(command.droneId)}/emergency-requests`,
      {
        method: "POST",
        signal,
        headers: { "Idempotency-Key": command.idempotencyKey },
        body: JSON.stringify(command)
      }
    );
  }
};
