
import { useState } from "react";
import { BrowserRouter, Link, Navigate, Route, Routes, useLocation } from "react-router-dom";
import { consoleRoutes } from "./routes";

const env = (import.meta as ImportMeta & {
  env: Record<string, string | undefined>
}).env;


const consoleStyles = `
  :root {
    font-family: Inter, ui-sans-serif, system-ui, -apple-system, sans-serif;
    color: #e5eaf2;
    background: #0b1120;
    font-synthesis: none;
    text-rendering: optimizeLegibility;
  }
  * { box-sizing: border-box; }
  body { margin: 0; min-width: 320px; }
  button, input, select, textarea { font: inherit; }
  button {
    padding: 10px 14px; border: 1px solid #344256; border-radius: 8px;
    color: #eef4ff; background: #23334b; cursor: pointer;
  }
  button:hover:not(:disabled) { background: #304766; }
  button:disabled { opacity: .45; cursor: not-allowed; }
  button.danger { background: #7f1d2d; border-color: #be5261; }
  input, select, textarea {
    display: block; width: 100%; margin: 6px 0 14px; padding: 10px;
    border: 1px solid #344256; border-radius: 8px;
    background: #111b2d; color: #eef4ff;
  }
  label { display: block; margin: 10px 0; }
  h1 { margin-top: 0; font-size: 28px; }
  h2 { font-size: 18px; margin-top: 0; }
  h3 { font-size: 14px; text-transform: capitalize; }
  p { line-height: 1.5; }
  small, .muted { color: #9aa9bf; }
  .app-shell { display: flex; min-height: 100vh; }
  .sidebar {
    width: 245px; flex-shrink: 0; padding: 22px 14px;
    background: #101827; border-right: 1px solid #263449;
    display: flex; flex-direction: column; gap: 22px;
  }
  .brand { display: flex; align-items: center; gap: 12px; }
  .brand strong, .brand small { display: block; }
  .brand small { margin-top: 4px; }
  .brand-mark {
    display: grid; place-items: center; width: 38px; height: 38px;
    border-radius: 10px; background: #315c9b; font-weight: 800;
  }
  .region-picker { font-size: 12px; color: #9aa9bf; }
  .region-picker input { margin-bottom: 0; }
  nav { display: grid; gap: 4px; }
  .nav-link {
    display: block; padding: 10px 12px; border-radius: 8px;
    text-decoration: none; color: #bac7d9;
  }
  .nav-link:hover, .nav-link.active { background: #22344d; color: #fff; }
  .sidebar-footer { margin-top: auto; display: grid; gap: 8px; }
  .main-area { min-width: 0; flex: 1; }
  .topbar {
    min-height: 60px; display: flex; align-items: center;
    justify-content: space-between; gap: 12px; padding: 14px 28px;
    border-bottom: 1px solid #263449; background: #101827;
    text-transform: capitalize;
  }
  .region-tag, .pill {
    display: inline-block; border: 1px solid #344256; border-radius: 99px;
    padding: 4px 9px; font-size: 12px;
  }
  .page-container { padding: 28px; }
  .page { display: grid; gap: 18px; }
  .panel, .metric-card {
    min-width: 0; padding: 18px; border: 1px solid #263449;
    border-radius: 12px; background: #111b2d;
  }
  .metric-grid {
    display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px;
  }
  .metric-card { display: grid; gap: 12px; }
  .metric-card strong { font-size: 26px; }
  .content-grid {
    display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px;
  }
  .board-grid {
    display: grid; grid-template-columns: repeat(3, minmax(220px, 1fr));
    gap: 12px; align-items: start; overflow-x: auto;
  }
  .mission-card, .list-item {
    padding: 12px 0; border-bottom: 1px solid #263449;
  }
  .mission-card { padding: 12px; margin: 10px 0; border: 1px solid #263449; border-radius: 8px; }
  .split { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
  .button-row { display: flex; flex-wrap: wrap; gap: 8px; margin: 12px 0; }
  .notice { padding: 12px; border: 1px solid #805d30; border-radius: 8px; background: #382b1b; }
  .status { font-size: 12px; text-transform: uppercase; }
  .status-pass, .status-healthy { color: #67d6a0; }
  .status-fail, .status-critical, .status-unavailable { color: #ff8794; }
  .status-warning, .status-degraded { color: #ffd17c; }
  .status-unknown { color: #a8b6cb; }
  .table-wrap { overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; text-align: left; font-size: 13px; }
  th, td { padding: 12px 10px; border-bottom: 1px solid #263449; white-space: nowrap; }
  th { color: #9aa9bf; font-weight: 600; }
  @media (max-width: 1000px) {
    .sidebar { width: 205px; }
    .metric-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .content-grid { grid-template-columns: 1fr; }
    .page-container { padding: 18px; }
  }
  @media (max-width: 650px) {
    .app-shell { display: block; }
    .sidebar { width: 100%; gap: 12px; }
    nav { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .sidebar-footer { margin-top: 0; }
    .topbar { padding: 12px 18px; }
    .metric-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  }
`;


function ConsoleLayout() {
  const location = useLocation();
  const [regionId, setRegionId] = useState(env.VITE_DEFAULT_REGION || "ap-south-1");

  return <div className="app-shell">
    <aside className="sidebar">
      <div className="brand"><span className="brand-mark">F</span>
        <div><strong>FleetOps</strong><small>Operator Console</small></div>
      </div>
      <label className="region-picker">Operational region
        <input value={regionId} onChange={e => setRegionId(e.target.value.trim())}
          aria-label="Operational region ID" />
      </label>
      <nav aria-label="Main navigation">
        {consoleRoutes.map(item => <Link key={item.path} to={item.path}
          className={`nav-link ${location.pathname === item.path ? "active" : ""}`}>
          {item.label}
        </Link>)}
      </nav>
      <div className="sidebar-footer">
        <span className="status status-unknown">Backend-authoritative</span>
        <small>UI is not a flight-safety authority.</small>
      </div>
    </aside>
    <main className="main-area">
      <header className="topbar">
        <div><span className="muted">Operations / </span>{location.pathname === "/" ? "Dashboard" : location.pathname.slice(1)}</div>
        <span className="region-tag">{regionId || "No region selected"}</span>
      </header>
      <div className="page-container">
        <Routes>
          {consoleRoutes.map(({ path, component: Page }) => <Route key={path} path={path}
            element={<Page regionId={regionId} />} />)}
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </div>
    </main>
  </div>;
}

export default function App() {
  return <BrowserRouter><ConsoleLayout /></BrowserRouter>;
}
