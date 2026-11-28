
import type { OperationalWarning } from "../types/flight";

export function AirspaceWarnings({ warnings }: { warnings: OperationalWarning[] }) {
  const items = warnings.filter(w => w.source === "airspace" || w.source === "safety");
  return <section className="panel">
    <h2>Airspace and safety warnings</h2>
    {items.length === 0 && <p>No warnings were returned. Absence of warnings does not establish that the airspace is clear.</p>}
    {items.map(w => <article className="list-item" key={w.id}>
      <div className="split"><strong>{w.severity.toUpperCase()}</strong><small>{w.observedAt}</small></div>
      <p>{w.message}</p>
    </article>)}
  </section>;
}
