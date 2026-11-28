import { useEffect, useState } from "react";
import { operationsApi, type RegionalHealthRecord } from "../services/api";

export default function RegionalHealth() {
  const [items, setItems] = useState<RegionalHealthRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.regions()
      .then((data) => { if (active) setItems(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Failed to load regions");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Regional cells</h2>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Region</th><th>Status</th><th>Missions</th><th>Drones</th><th>API p95</th><th>Observed</th></tr></thead>
          <tbody>
            {items.map((item) => (
              <tr key={item.regionId}>
                <td>{item.regionId}</td>
                <td className={item.status === "healthy" ? "success" : item.status === "unknown" ? "" : "warning"}>{item.status}</td>
                <td>{item.activeMissions}</td><td>{item.activeDrones}</td>
                <td>{item.apiLatencyP95Ms} ms</td><td>{new Date(item.observedAt).toLocaleString()}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}