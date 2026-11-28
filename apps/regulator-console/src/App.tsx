import { NavLink, Outlet } from "react-router-dom";
import { routes } from "./routes";

export default function App() {
  return (
    <div className="app-shell">
      <style>{`
        :root {
          font-family: Inter, ui-sans-serif, system-ui, sans-serif;
          color: #e6edf7;
          background: #0b1220;
          font-synthesis: none;
        }
        * { box-sizing: border-box; }
        body { margin: 0; }
        a { color: inherit; text-decoration: none; }
        .app-shell { min-height: 100vh; }
        .topbar {
          display: flex; align-items: center; justify-content: space-between;
          gap: 16px; padding: 16px 24px; background: #111c2e;
          border-bottom: 1px solid #29374c; flex-wrap: wrap;
        }
        .brand { font-weight: 800; letter-spacing: .02em; }
        .muted { color: #9cabc0; }
        .nav { display: flex; flex-wrap: wrap; gap: 8px; }
        .nav a { padding: 8px 10px; border-radius: 7px; color: #b6c4d8; }
        .nav a.active { color: white; background: #263b59; }
        main { max-width: 1440px; margin: auto; padding: 24px; }
        h1 { font-size: 26px; margin: 0 0 8px; }
        h2 { font-size: 17px; margin: 0 0 12px; }
        p { line-height: 1.5; }
        .grid { display: grid; grid-template-columns: repeat(auto-fit,minmax(230px,1fr)); gap: 16px; margin: 20px 0; }
        .panel { padding: 18px; border: 1px solid #29374c; border-radius: 12px; background: #111c2e; min-width: 0; }
        .metric { font-size: 28px; font-weight: 800; margin: 8px 0; }
        .row { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
        .pill { display: inline-block; padding: 4px 8px; border-radius: 999px; background: #24344a; font-size: 12px; }
        .warning { color: #ffd58a; }
        .danger { color: #ff9b9b; }
        .success { color: #8de2b0; }
        .error { color: #ffabab; }
        .toolbar { display: flex; flex-wrap: wrap; gap: 8px; margin: 16px 0; }
        button, input, select { font: inherit; color: inherit; background: #17253a; border: 1px solid #394c65; border-radius: 7px; padding: 9px 11px; }
        button { cursor: pointer; }
        button:disabled { cursor: not-allowed; opacity: .55; }
        table { width: 100%; border-collapse: collapse; font-size: 14px; }
        th, td { text-align: left; padding: 11px 9px; border-bottom: 1px solid #29374c; vertical-align: top; }
        th { color: #9cabc0; font-weight: 600; }
        .table-wrap { overflow-x: auto; }
        .notice { padding: 12px; border-left: 3px solid #e0ae53; background: #30291d; margin: 12px 0; }
        @media(max-width: 600px) { main { padding: 16px; } .topbar { padding: 14px; } }
      `}</style>
      <header className="topbar">
        <div>
          <div className="brand">AIRSPACE / REGULATORY OVERSIGHT</div>
          <small className="muted">Read-only oversight workspace</small>
        </div>
        <nav className="nav" aria-label="Primary navigation">
          {routes.map((route) => (
            <NavLink key={route.path} to={route.path} end={route.path === "/"}>
              {route.label}
            </NavLink>
          ))}
        </nav>
      </header>
      <main>
        <Outlet />
      </main>
    </div>
  );
}