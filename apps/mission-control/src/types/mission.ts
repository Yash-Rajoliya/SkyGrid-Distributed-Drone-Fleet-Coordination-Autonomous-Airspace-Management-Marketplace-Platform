export type MissionPriority = "low" | "normal" | "high" | "critical";

export type MissionAutonomyMode =
  | "human_controlled"
  | "semi_autonomous"
  | "fully_autonomous";

export type MissionStatus =
  | "draft"
  | "pending_approval"
  | "planned"
  | "assigned"
  | "active"
  | "paused"
  | "completed"
  | "failed"
  | "cancelled";

export type SafetyStatus = "pending" | "approved" | "rejected" | "failed";

export type AirspaceReservationStatus =
  | "unreserved"
  | "pending"
  | "reserved"
  | "rejected"
  | "expired";

export type DroneAvailabilityStatus =
  | "available"
  | "in_flight"
  | "maintenance"
  | "offline"
  | "disconnected"
  | "emergency";

export interface CandidateDrone {
  id: string;
  name?: string;
  status: DroneAvailabilityStatus | string;
}

export interface Coordinate {
  latitude: number;
  longitude: number;
  altitudeM: number;
}

export interface MissionWaypoint extends Coordinate {
  id?: string;
  eta?: string;
}

export interface MissionDraftInput {
  regionId: string;
  name: string;
  priority: MissionPriority;
  autonomyMode: MissionAutonomyMode;
  humanApprovalRequired: boolean;
  origin: Coordinate;
  destination: Coordinate;
  waypoints: MissionWaypoint[];
}

export interface MissionRecord extends MissionDraftInput {
  id: string;
  status: MissionStatus;
  version: number;
  updatedAt: string;
  safetyStatus: SafetyStatus;
  airspaceReservationStatus: AirspaceReservationStatus;
  assignedDroneIds: string[];
  availableDrones?: CandidateDrone[];
  validationErrors?: string[];
}

export interface MissionEvent {
  id: string;
  type: string;
  timestamp: string;
  detail: string;
  actor: string;
}

export interface MissionRequestResult {
  requestId: string;
  status: string;
  message?: string;
  mission?: MissionRecord;
}