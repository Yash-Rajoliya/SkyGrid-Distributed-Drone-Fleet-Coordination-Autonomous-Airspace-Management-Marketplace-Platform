import { useEffect, useState } from "react";
import { operationsApi, type IncidentRecord } from "../services/api";

export default function IncidentTimeline() {
  const [items, setItems] = useState<IncidentRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.incidents()
      .then((data) => {
        if (active) setItems([...data].sort((a, b) =>
          Date.parse(b.updatedAt) - Date.parse(a.updatedAt)
        ));
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Failed to load incidents");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Incident timeline</h2>
      {error && <p className="error">{error}</p>}
      {items.length === 0 && !error && <p className="muted">No incident records returned.</p>}
      {items.map((item) => (
        <article key={item.id} style={{ padding: "12px 0", borderBottom: "1px solid #29374c" }}>
          <div className="row">
            <strong>{item.title}</strong>
            <span className={item.severity === "critical" || item.severity === "high" ? "danger" : "warning"}>{item.severity}</span>
          </div>
          <p>{item.summary}</p>
          <small className="muted">
            {item.regionId} · {item.status} · Updated {new Date(item.updatedAt).toLocaleString()}
            {item.owner ? ` · Owner: ${item.owner}` : ""}
          </small>
        </article>
      ))}
    </section>
  );
}