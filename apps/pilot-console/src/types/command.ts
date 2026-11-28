
export type PilotCommandType =
  | "hold_position"
  | "resume_mission"
  | "return_to_home"
  | "request_takeover"
  | "request_emergency_action";

export interface PilotCommandRequest {
  commandId: string;
  idempotencyKey: string;
  droneId: string;
  missionId: string;
  regionId: string;
  type: PilotCommandType;
  sequence: number;
  issuedAt: string;
  expiresAt: string;
  reason: string;
}

export type CommandRequestStatus =
  | "accepted"
  | "pending"
  | "rejected"
  | "expired"
  | "unknown";

export interface CommandRequestResult {
  commandId: string;
  status: CommandRequestStatus;
  message?: string;
  acceptedAt?: string;
  authoritativeStateConfirmed: boolean;
}
