import { useEffect, useState } from "react";
import { operationsApi, type KafkaHealthRecord } from "../services/api";

export default function KafkaHealth() {
  const [items, setItems] = useState<KafkaHealthRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.kafka()
      .then((data) => { if (active) setItems(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Failed to load Kafka health");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Kafka clusters</h2>
      {error && <p className="error">{error}</p>}
      <div className="grid">
        {items.map((item) => (
          <div className="panel" key={item.clusterId}>
            <div className="row"><strong>{item.clusterId}</strong><span className="pill">{item.status}</span></div>
            <p className="muted">{item.regionId}</p>
            <div>Broker count: <strong>{item.brokerCount}</strong></div>
            <div>Consumer lag: <strong className={item.consumerLag > 10000 ? "warning" : ""}>{item.consumerLag.toLocaleString()}</strong></div>
            <div>Under-replicated partitions: <strong className={item.underReplicatedPartitions > 0 ? "danger" : ""}>{item.underReplicatedPartitions}</strong></div>
          </div>
        ))}
      </div>
    </section>
  );
}