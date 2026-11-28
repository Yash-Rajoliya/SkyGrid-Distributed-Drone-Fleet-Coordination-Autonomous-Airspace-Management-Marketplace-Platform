
export type MissionStatus =
  | "draft"
  | "pending_approval"
  | "planned"
  | "assigned"
  | "ready"
  | "active"
  | "paused"
  | "completed"
  | "failed"
  | "cancelled";

export type MissionPriority = "low" | "normal" | "high" | "critical";

export type MissionAutonomyMode =
  | "human_controlled"
  | "semi_autonomous"
  | "fully_autonomous";

export interface Coordinate {
  latitude: number;
  longitude: number;
  altitudeM: number;
}

export interface MissionWaypoint {
  id: string;
  position: Coordinate;
  sequence: number;
  estimatedArrival?: string;
  status: "pending" | "current" | "passed" | "unknown";
}

export interface MissionRecord {
  id: string;
  regionId: string;
  name: string;
  status: MissionStatus;
  priority: MissionPriority;
  origin: Coordinate;
  destination: Coordinate;
  waypoints: MissionWaypoint[];
  assignedDroneIds: string[];
  autonomyMode: MissionAutonomyMode;
  humanApprovalRequired: boolean;
  safetyStatus: "pending" | "approved" | "rejected" | "unknown";
  airspaceReservationStatus: "not_requested" | "pending" | "reserved" | "rejected";
  createdAt: string;
  updatedAt: string;
  version: number;
}

export interface MissionEvent {
  id: string;
  missionId: string;
  timestamp: string;
  type: string;
  actor: string;
  detail: string;
}

export interface MissionDraftInput {
  regionId: string;
  name: string;
  priority: MissionPriority;
  origin: Coordinate;
  destination: Coordinate;
  waypoints: MissionWaypoint[];
  autonomyMode: MissionAutonomyMode;
  humanApprovalRequired: boolean;
}

export interface MissionRequestResult {
  requestId: string;
  status: "accepted" | "pending" | "rejected";
  message?: string;
}
