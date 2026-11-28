import { useEffect, useState } from "react";
import { operationsApi, type ShardHealthRecord } from "../services/api";

export default function ShardHealth() {
  const [items, setItems] = useState<ShardHealthRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.shards()
      .then((data) => { if (active) setItems(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Failed to load shards");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Mission shards and leases</h2>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Shard</th><th>Region</th><th>Status</th><th>Active leases</th><th>Lease conflicts</th><th>Queue depth</th></tr></thead>
          <tbody>
            {items.map((item) => (
              <tr key={item.shardId}>
                <td>{item.shardId}</td><td>{item.regionId}</td><td>{item.status}</td>
                <td>{item.activeLeases}</td>
                <td className={item.leaseConflicts > 0 ? "danger" : ""}>{item.leaseConflicts}</td>
                <td>{item.queueDepth.toLocaleString()}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="muted">Lease metrics are observational. Fencing-token enforcement remains a backend responsibility.</p>
    </section>
  );
}