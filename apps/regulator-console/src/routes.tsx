import { Navigate, Route, Routes } from "react-router-dom";
import App from "./App";
import DashboardPage from "./pages/DashboardPage";
import AirspacePage from "./pages/AirspacePage";
import CompliancePage from "./pages/CompliancePage";
import ReportsPage from "./pages/ReportsPage";

export const routes = [
  { path: "/", label: "Overview" },
  { path: "/airspace", label: "Airspace" },
  { path: "/compliance", label: "Compliance" },
  { path: "/reports", label: "Reports" }
];

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<App />}>
        <Route index element={<DashboardPage />} />
        <Route path="airspace" element={<AirspacePage />} />
        <Route path="compliance" element={<CompliancePage />} />
        <Route path="reports" element={<ReportsPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}