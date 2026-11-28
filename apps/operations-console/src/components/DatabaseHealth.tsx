import { useEffect, useState } from "react";
import { operationsApi, type DatabaseHealthRecord } from "../services/api";

export default function DatabaseHealth() {
  const [items, setItems] = useState<DatabaseHealthRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.databases()
      .then((data) => { if (active) setItems(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Failed to load databases");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Database health</h2>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Cluster</th><th>Region</th><th>Status</th><th>Connections</th><th>Replication lag</th></tr></thead>
          <tbody>
            {items.map((item) => (
              <tr key={item.clusterId}>
                <td>{item.clusterId}</td><td>{item.regionId}</td><td>{item.status}</td>
                <td className={item.connectionUtilizationPercent >= 85 ? "warning" : ""}>{item.connectionUtilizationPercent}%</td>
                <td className={item.replicationLagMs > 1000 ? "warning" : ""}>{item.replicationLagMs} ms</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}