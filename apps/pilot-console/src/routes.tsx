
import type { ComponentType } from "react";
import type { FlightMission, FlightTelemetry, OperationalWarning } from "./types/flight";
import type { PilotCommandType } from "./types/command";
import { PilotDashboardPage } from "./pages/PilotDashboardPage";
import { ActiveFlightPage } from "./pages/ActiveFlightPage";
import { MissionPage } from "./pages/MissionPage";
import { EmergencyPage } from "./pages/EmergencyPage";

export interface PilotRouteProps {
  flight: FlightTelemetry | null;
  mission: FlightMission | null;
  warnings: OperationalWarning[];
  error: string | null;
  onRequest: (type: PilotCommandType, reason: string) => Promise<void>;
}

export interface PilotRoute {
  path: string;
  label: string;
  component: ComponentType<PilotRouteProps>;
}

export const pilotRoutes: PilotRoute[] = [
  { path: "/", label: "Dashboard", component: PilotDashboardPage },
  { path: "/flight", label: "Active flight", component: ActiveFlightPage },
  { path: "/mission", label: "Mission", component: MissionPage },
  { path: "/emergency", label: "Emergency", component: EmergencyPage }
];
