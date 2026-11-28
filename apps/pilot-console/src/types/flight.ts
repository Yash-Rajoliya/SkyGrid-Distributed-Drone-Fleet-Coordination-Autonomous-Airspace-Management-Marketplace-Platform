
export type FlightStatus =
  | "preflight"
  | "ready"
  | "active"
  | "paused"
  | "returning"
  | "landed"
  | "aborted"
  | "emergency"
  | "unknown";

export type PilotAutonomyMode =
  | "human_controlled"
  | "semi_autonomous"
  | "fully_autonomous";

export interface FlightPosition {
  latitude: number;
  longitude: number;
  altitudeM: number;
  headingDegrees?: number;
  speedMps?: number;
}

export interface FlightTelemetry {
  droneId: string;
  regionId: string;
  observedAt: string;
  position?: FlightPosition;
  batteryPercent?: number;
  linkQualityPercent?: number;
  flightStatus: FlightStatus;
  autonomyMode: PilotAutonomyMode;
  humanTakeoverActive: boolean;
  emergencyActive: boolean;
  telemetryFresh: boolean;
}

export interface RouteWaypoint {
  id: string;
  position: FlightPosition;
  estimatedArrival?: string;
  status: "pending" | "current" | "passed" | "unknown";
}

export interface FlightMission {
  missionId: string;
  droneId: string;
  regionId: string;
  status: FlightStatus;
  waypoints: RouteWaypoint[];
  safetyApproval: "approved" | "pending" | "rejected" | "unknown";
  lastUpdatedAt: string;
}

export interface OperationalWarning {
  id: string;
  severity: "info" | "warning" | "critical";
  source: "airspace" | "weather" | "link" | "battery" | "safety";
  message: string;
  observedAt: string;
  acknowledged?: boolean;
}
