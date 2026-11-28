import { Navigate, Route, Routes } from "react-router-dom";
import App from "./App";
import OperationsDashboardPage from "./pages/OperationsDashboardPage";
import RegionalHealthPage from "./pages/RegionalHealthPage";
import InfrastructurePage from "./pages/InfrastructurePage";
import IncidentsPage from "./pages/IncidentsPage";
import RunbooksPage from "./pages/RunbooksPage";

export const routes = [
  { path: "/", label: "Overview" },
  { path: "/regions", label: "Regions" },
  { path: "/infrastructure", label: "Infrastructure" },
  { path: "/incidents", label: "Incidents" },
  { path: "/runbooks", label: "Runbooks" }
];

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<App />}>
        <Route index element={<OperationsDashboardPage />} />
        <Route path="regions" element={<RegionalHealthPage />} />
        <Route path="infrastructure" element={<InfrastructurePage />} />
        <Route path="incidents" element={<IncidentsPage />} />
        <Route path="runbooks" element={<RunbooksPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}