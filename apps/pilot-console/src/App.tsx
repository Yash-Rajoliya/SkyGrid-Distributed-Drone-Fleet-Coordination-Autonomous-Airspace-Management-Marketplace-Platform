
import { useState } from "react";
import { BrowserRouter, Link, Route, Routes, Navigate, useLocation } from "react-router-dom";
import { pilotRoutes, type PilotRouteProps } from "./routes";
import type { FlightMission, FlightTelemetry, OperationalWarning } from "./types/flight";
import type { PilotCommandType, PilotCommandRequest } from "./types/command";
import { pilotCommandService } from "./services/command";

const env = (import.meta as ImportMeta & {
  env: Record<string, string | undefined>
}).env;

function createId(): string {
  return crypto.randomUUID();
}

function Shell() {
  const location = useLocation();
  const [regionId, setRegionId] = useState(env.VITE_DEFAULT_REGION || "ap-south-1");
  const [droneId, setDroneId] = useState("");
  const [missionId, setMissionId] = useState("");
  const [flight, setFlight] = useState<FlightTelemetry | null>(null);
  const [mission, setMission] = useState<FlightMission | null>(null);
  const [warnings] = useState<OperationalWarning[]>([]);
  const [error, setError] = useState<string | null>("No live flight feed connected.");

  async function onRequest(type: PilotCommandType, reason: string) {
    if (!flight || !mission) throw new Error("A current authoritative flight and mission are required.");
    if (flight.regionId !== regionId || mission.regionId !== regionId) {
      throw new Error("Selected region does not match the loaded flight.");
    }

    const now = Date.now();
    const command: PilotCommandRequest = {
      commandId: createId(),
      idempotencyKey: createId(),
      droneId: flight.droneId,
      missionId: mission.missionId,
      regionId,
      type,
      sequence: now,
      issuedAt: new Date(now).toISOString(),
      expiresAt: new Date(now + 10_000).toISOString(),
      reason
    };

    const result = type === "request_takeover"
      ? await pilotCommandService.requestTakeover(command)
      : type === "request_emergency_action"
        ? await pilotCommandService.requestEmergencyAction(command)
        : await pilotCommandService.submit(command);

    setError(result.message ?? `Request status: ${result.status}`);
    if (!result.authoritativeStateConfirmed) {
      setError(`Request ${result.commandId} status: ${result.status}. State change not confirmed.`);
    }
  }

  const props: PilotRouteProps = {
    flight, mission, warnings, error, onRequest
  };

  return <div className="app-shell">
    <aside className="sidebar">
      <div className="brand"><strong>PilotOps</strong><small>Flight console</small></div>
      <label>Region<input value={regionId} onChange={e => setRegionId(e.target.value.trim())} /></label>
      <label>Drone ID<input value={droneId} onChange={e => setDroneId(e.target.value.trim())} /></label>
      <label>Mission ID<input value={missionId} onChange={e => setMissionId(e.target.value.trim())} /></label>
      <p className="notice">Flight and mission data are unavailable until an authenticated live data integration is configured.</p>
      <nav>{pilotRoutes.map(r => <Link key={r.path} className={`nav-link ${location.pathname === r.path ? "active" : ""}`} to={r.path}>{r.label}</Link>)}</nav>
    </aside>
    <main className="main-area">
      <header className="topbar">Pilot operations <span>{regionId || "No region selected"}</span></header>
      <div className="page-container"><Routes>
        {pilotRoutes.map(r => {
          const Page = r.component;
          return <Route key={r.path} path={r.path} element={<Page {...props} />} />;
        })}
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes></div>
    </main>
  </div>;
}

export default function App() {
  return <BrowserRouter><Shell /></BrowserRouter>;
}
