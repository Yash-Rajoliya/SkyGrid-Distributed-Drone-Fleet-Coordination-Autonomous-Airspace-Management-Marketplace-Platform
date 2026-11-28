
import type { ComponentType } from "react";
import { DashboardPage } from "./pages/DashboardPage";
import { FleetPage } from "./pages/FleetPage";
import { DronePage } from "./pages/DronePage";
import { MissionPage } from "./pages/MissionPage";
import { AirspacePage } from "./pages/AirspacePage";
import { MarketplacePage } from "./pages/MarketplacePage";
import { AutonomyPage } from "./pages/AutonomyPage";
import { SafetyPage } from "./pages/SafetyPage";
import { ConflictsPage } from "./pages/ConflictsPage";
import { TelemetryPage } from "./pages/TelemetryPage";
import { IncidentsPage } from "./pages/IncidentsPage";
import { AuditPage } from "./pages/AuditPage";

interface RegionPageProps { regionId: string }
interface StaticPageProps {}
type PageComponent = ComponentType<RegionPageProps | StaticPageProps>;

export interface ConsoleRoute {
  path: string;
  label: string;
  component: PageComponent;
}

export const consoleRoutes: ConsoleRoute[] = [
  { path: "/", label: "Dashboard", component: DashboardPage },
  { path: "/fleet", label: "Fleet", component: FleetPage },
  { path: "/drones", label: "Drones", component: DronePage },
  { path: "/missions", label: "Missions", component: MissionPage },
  { path: "/airspace", label: "Airspace", component: AirspacePage },
  { path: "/marketplace", label: "Marketplace", component: MarketplacePage },
  { path: "/autonomy", label: "Autonomy", component: AutonomyPage },
  { path: "/safety", label: "Safety", component: SafetyPage },
  { path: "/conflicts", label: "Conflicts", component: ConflictsPage },
  { path: "/telemetry", label: "Telemetry", component: TelemetryPage },
  { path: "/incidents", label: "Incidents", component: IncidentsPage },
  { path: "/audit", label: "Audit", component: AuditPage }
];
