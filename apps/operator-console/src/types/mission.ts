
import type { GeoPoint } from "./drone";

export type MissionStatus =
  | "draft" | "pending_approval" | "planned" | "assigned"
  | "active" | "paused" | "completed" | "failed" | "cancelled";

export interface Mission {
  id: string;
  regionId: string;
  status: MissionStatus;
  priority: "low" | "normal" | "high" | "critical";
  origin: GeoPoint;
  destination: GeoPoint;
  assignedDroneIds: string[];
  createdAt: string;
  updatedAt: string;
  humanApprovalRequired: boolean;
  safetyStatus: "pending" | "approved" | "rejected" | "unknown";
}
