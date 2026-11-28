
import type { GeoPoint } from "./drone";

export interface TelemetryEvent {
  eventId: string;
  droneId: string;
  regionId: string;
  timestamp: string;
  position?: GeoPoint;
  batteryPercent?: number;
  speedMps?: number;
  altitudeM?: number;
  linkQualityPercent?: number;
  eventType: "position" | "health" | "battery" | "command_ack" | "emergency";
}

export interface TelemetrySnapshot {
  regionId: string;
  eventsPerSecond: number | null;
  consumerLagMs: number | null;
  connectedDrones: number | null;
  lastEventAt?: string;
}
