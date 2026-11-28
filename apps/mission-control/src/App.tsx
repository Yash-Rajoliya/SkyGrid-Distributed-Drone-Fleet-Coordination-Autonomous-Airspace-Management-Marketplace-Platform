
import { useState } from "react";
import { BrowserRouter, Link, Navigate, Route, Routes, useLocation } from "react-router-dom";
import { missionRoutes } from "./routes";

const env = (import.meta as ImportMeta & {
  env: Record<string, string | undefined>
}).env;

function Shell() {
  const location = useLocation();
  const [regionId, setRegionId] = useState(env.VITE_DEFAULT_REGION || "ap-south-1");
  const [missionId, setMissionId] = useState("");

  return <div className="app-shell">
    <style>{`
      :root { font-family: Inter, ui-sans-serif, system-ui, sans-serif; color: #e5eaf2; background: #0b1120; }
      * { box-sizing: border-box; }
      body { margin: 0; min-width: 320px; }
      input, select, textarea, button { font: inherit; }
      input, select, textarea { display: block; width: 100%; margin: 6px 0 14px; padding: 10px; border: 1px solid #344256; border-radius: 8px; color: #eef4ff; background: #111b2d; }
      button { padding: 10px 14px; border: 1px solid #344256; border-radius: 8px; color: #eef4ff; background: #23334b; cursor: pointer; margin: 4px; }
      button:disabled { opacity: .45; cursor: not-allowed; }
      label { display: block; margin: 10px 0; }
      .app-shell { display: flex; min-height: 100vh; }
      .sidebar { width: 240px; flex-shrink: 0; padding: 22px 14px; background: #101827; border-right: 1px solid #263449; }
      .sidebar strong, .sidebar small { display: block; }
      .sidebar small, .muted { color: #9aa9bf; }
      nav { display: grid; gap: 5px; margin-top: 20px; }
      .nav-link { color: #bac7d9; padding: 10px 12px; text-decoration: none; border-radius: 8px; }
      .nav-link.active, .nav-link:hover { color: white; background: #22344d; }
      .main-area { flex: 1; min-width: 0; }
      .topbar { display: flex; justify-content: space-between; padding: 18px 28px; background: #101827; border-bottom: 1px solid #263449; }
      .page-container { padding: 26px; }
      .page { display: grid; gap: 18px; }
      h1 { font-size: 28px; margin: 0; } h2 { font-size: 18px; margin-top: 0; }
      .panel, .metric-card { min-width: 0; padding: 18px; border: 1px solid #263449; border-radius: 12px; background: #111b2d; }
      .metric-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
      .metric-card { display: grid; gap: 10px; } .metric-card strong { font-size: 24px; }
      .content-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
      .split { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
      .list-item { padding: 12px 0; border-bottom: 1px solid #263449; }
      .notice { padding: 12px; border: 1px solid #805d30; border-radius: 8px; background: #382b1b; }
      .check-row { display: flex; gap: 10px; align-items: center; }
      .check-row input { width: auto; margin: 0; }
      fieldset { border: 1px solid #344256; border-radius: 8px; margin: 12px 0; }
      legend { color: #bac7d9; }
      ol { padding-left: 24px; }
      @media (max-width: 850px) { .metric-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .content-grid { grid-template-columns: 1fr; } }
      @media (max-width: 650px) { .app-shell { display: block; } .sidebar { width: 100%; } nav { grid-template-columns: repeat(2, minmax(0, 1fr)); } .page-container { padding: 16px; } .topbar { padding: 14px 16px; } }
    `}</style>
    <aside className="sidebar">
      <strong>FleetOps</strong><small>Mission Control</small>
      <label>Region ID<input value={regionId} onChange={e => setRegionId(e.target.value.trim())} /></label>
      <label>Mission ID<input value={missionId} onChange={e => setMissionId(e.target.value.trim())} /></label>
      <nav aria-label="Mission navigation">
        {missionRoutes.map(r => <Link key={r.path} to={r.path}
          className={`nav-link ${location.pathname === r.path ? "active" : ""}`}>
          {r.label}
        </Link>)}
      </nav>
      <p className="muted">Planning and execution requests are validated by backend services.</p>
    </aside>
    <main className="main-area">
      <header className="topbar">
        <span>Mission operations</span><span>{regionId || "No region selected"}</span>
      </header>
      <div className="page-container">
        <Routes>
          {missionRoutes.map(({ path, component: Page }) => <Route key={path} path={path}
            element={<Page regionId={regionId} missionId={missionId} />} />)}
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </div>
    </main>
  </div>;
}

export default function App() {
  return <BrowserRouter><Shell /></BrowserRouter>;
}
