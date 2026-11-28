
import type { Drone } from "./drone";

export interface FleetSummary {
  regionId: string;
  total: number;
  available: number;
  inFlight: number;
  charging: number;
  maintenance: number;
  offline: number;
  emergency: number;
  averageBatteryPercent: number | null;
  drones: Drone[];
}

export interface RegionalHealth {
  regionId: string;
  status: "healthy" | "degraded" | "unavailable";
  activeDrones: number;
  activeMissions: number;
  eventLagMs: number | null;
  updatedAt: string;
}
