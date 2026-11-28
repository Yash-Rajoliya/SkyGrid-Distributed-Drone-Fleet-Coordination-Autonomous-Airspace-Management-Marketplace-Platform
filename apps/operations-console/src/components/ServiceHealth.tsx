import { useEffect, useState } from "react";
import { operationsApi, type ServiceHealthRecord } from "../services/api";

export default function ServiceHealth() {
  const [items, setItems] = useState<ServiceHealthRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.services()
      .then((data) => { if (active) setItems(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Failed to load services");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Service health</h2>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Service</th><th>Region</th><th>Status</th><th>Version</th><th>Uptime</th><th>Details</th></tr></thead>
          <tbody>
            {items.map((item) => (
              <tr key={`${item.regionId}:${item.serviceName}`}>
                <td>{item.serviceName}</td><td>{item.regionId}</td><td>{item.status}</td>
                <td>{item.version}</td><td>{Math.floor(item.uptimeSeconds / 3600)}h</td><td>{item.detail ?? "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}