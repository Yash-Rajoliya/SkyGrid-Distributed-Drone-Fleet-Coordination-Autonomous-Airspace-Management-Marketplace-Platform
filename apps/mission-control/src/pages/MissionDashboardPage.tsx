
import { useEffect, useState } from "react";
import { missionService } from "../services/mission";
import type { MissionRecord } from "../types/mission";

export function MissionDashboardPage({ regionId }: { regionId: string }) {
  const [missions, setMissions] = useState<MissionRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);
    missionService.list(regionId, controller.signal)
      .then(setMissions)
      .catch(e => { if (!controller.signal.aborted) setError(e instanceof Error ? e.message : "Mission list unavailable"); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [regionId]);

  const statuses = ["draft", "pending_approval", "planned", "assigned", "active", "paused", "completed", "failed"];

  return <div className="page">
    <h1>Mission dashboard</h1>
    <p className="muted">Region: {regionId}</p>
    {loading && <p>Loading missions…</p>}
    {error && <p role="alert" className="notice">{error}</p>}
    <section className="metric-grid">{statuses.map(status =>
      <article className="metric-card" key={status}>
        <span className="muted">{status.replaceAll("_", " ")}</span>
        <strong>{missions.filter(m => m.status === status).length}</strong>
      </article>)}</section>
    <section className="panel"><h2>Recent missions</h2>
      <div className="table-wrap"><table><thead><tr>
        <th>Name</th><th>ID</th><th>Status</th><th>Priority</th><th>Safety</th><th>Airspace</th>
      </tr></thead><tbody>{missions.map(m => <tr key={m.id}>
        <td>{m.name}</td><td>{m.id}</td><td>{m.status}</td><td>{m.priority}</td>
        <td>{m.safetyStatus}</td><td>{m.airspaceReservationStatus}</td>
      </tr>)}</tbody></table></div>
      {missions.length === 0 && !loading && <p>No missions returned.</p>}
    </section>
  </div>;
}
