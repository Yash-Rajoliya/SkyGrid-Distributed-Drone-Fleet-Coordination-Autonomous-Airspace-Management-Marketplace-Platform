
import type { ComponentType } from "react";
import { MissionDashboardPage } from "./pages/MissionDashboardPage";
import { CreateMissionPage } from "./pages/CreateMissionPage";
import { MissionDetailsPage } from "./pages/MissionDetailsPage";
import { MissionReplayPage } from "./pages/MissionReplayPage";

export interface MissionRouteProps {
  regionId: string;
  missionId: string;
}

export interface MissionRoute {
  path: string;
  label: string;
  component: ComponentType<MissionRouteProps>;
}

export const missionRoutes: MissionRoute[] = [
  { path: "/", label: "Dashboard", component: MissionDashboardPage },
  { path: "/create", label: "Create mission", component: CreateMissionPage },
  { path: "/details", label: "Mission details", component: MissionDetailsPage },
  { path: "/replay", label: "Mission replay", component: MissionReplayPage }
];
