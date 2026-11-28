import { useEffect, useState } from "react";
import { operationsApi, type MissionWorkerRecord } from "../services/api";

export default function MissionWorkers() {
  const [items, setItems] = useState<MissionWorkerRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.workers()
      .then((data) => { if (active) setItems(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Failed to load workers");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Mission workers</h2>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Worker</th><th>Region</th><th>Status</th><th>Active jobs</th><th>Capacity</th><th>Heartbeat</th></tr></thead>
          <tbody>
            {items.map((item) => (
              <tr key={item.workerId}>
                <td>{item.workerId}</td><td>{item.regionId}</td><td>{item.status}</td>
                <td>{item.activeJobs}</td><td>{item.capacity}</td>
                <td>{new Date(item.lastHeartbeatAt).toLocaleString()}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}