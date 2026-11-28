
export type DroneStatus =
  | "available" | "assigned" | "in_flight" | "charging"
  | "maintenance" | "offline" | "emergency";

export type AutonomyMode = "human_controlled" | "semi_autonomous" | "fully_autonomous";

export interface GeoPoint {
  latitude: number;
  longitude: number;
  altitudeM?: number;
}

export interface Drone {
  id: string;
  name: string;
  regionId: string;
  status: DroneStatus;
  autonomyMode: AutonomyMode;
  position?: GeoPoint;
  batteryPercent: number;
  payloadCapacityKg: number;
  currentMissionId?: string;
  lastSeenAt?: string;
  health: "healthy" | "degraded" | "critical" | "unknown";
  takeoverActive: boolean;
  emergencyActive: boolean;
}
