
import type { Conflict } from "../types/airspace";

export function ConflictPanel({ conflicts }: { conflicts: Conflict[] }) {
  const open = conflicts.filter(c => c.status !== "resolved");
  return <section className="panel">
    <h2>Conflict monitor <span className="pill">{open.length} open</span></h2>
    {open.length === 0 && <p>No open conflicts reported.</p>}
    {open.map(c => <article className="list-item" key={c.id}>
      <div className="split"><strong>{c.severity.toUpperCase()}</strong><span>{c.status}</span></div>
      <p>{c.description}</p>
      <small>{c.droneIds.length} drone(s) · {c.missionIds.length} mission(s) · {c.detectedAt}</small>
    </article>)}
  </section>;
}
