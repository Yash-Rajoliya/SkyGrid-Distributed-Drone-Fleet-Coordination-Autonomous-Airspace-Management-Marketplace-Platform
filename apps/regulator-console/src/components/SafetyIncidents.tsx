import { useEffect, useState } from "react";
import { regulatorApi, type SafetyIncident } from "../services/api";

export default function SafetyIncidents() {
  const [incidents, setIncidents] = useState<SafetyIncident[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    regulatorApi.incidents()
      .then((data) => { if (active) setIncidents(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Unable to load incidents");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Safety incidents</h2>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>ID</th><th>Severity</th><th>Category</th><th>Region</th><th>Status</th><th>Occurred</th><th>Summary</th></tr></thead>
          <tbody>
            {incidents.map((incident) => (
              <tr key={incident.id}>
                <td>{incident.id}</td>
                <td className={incident.severity === "critical" || incident.severity === "high" ? "danger" : ""}>{incident.severity}</td>
                <td>{incident.category}</td><td>{incident.regionId}</td><td>{incident.status}</td>
                <td>{new Date(incident.occurredAt).toLocaleString()}</td><td>{incident.summary}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}