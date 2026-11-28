
import type { GeoPoint } from "./drone";

export interface AirspaceZone {
  id: string;
  regionId: string;
  name: string;
  kind: "restricted" | "controlled" | "corridor" | "temporary";
  active: boolean;
  minAltitudeM: number;
  maxAltitudeM: number;
  boundary: GeoPoint[];
  validFrom?: string;
  validUntil?: string;
}

export interface Conflict {
  id: string;
  regionId: string;
  severity: "low" | "medium" | "high" | "critical";
  status: "open" | "mitigating" | "resolved";
  droneIds: string[];
  missionIds: string[];
  description: string;
  detectedAt: string;
  resolution?: string;
}
