import { useEffect, useState } from "react";
import { regulatorApi, type FlightAuditRecord } from "../services/api";

export default function FlightAudit() {
  const [records, setRecords] = useState<FlightAuditRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    regulatorApi.flightAudits()
      .then((data) => { if (active) setRecords(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Unable to load audits");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Flight audit trail</h2>
      <p className="muted">Use the immutable audit reference to retrieve the authoritative event history.</p>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Mission</th><th>Drone</th><th>Region</th><th>Started</th><th>Ended</th><th>Outcome</th><th>Audit reference</th></tr></thead>
          <tbody>
            {records.map((record) => (
              <tr key={record.id}>
                <td>{record.missionId}</td><td>{record.droneId}</td><td>{record.regionId}</td>
                <td>{new Date(record.startedAt).toLocaleString()}</td>
                <td>{record.endedAt ? new Date(record.endedAt).toLocaleString() : "In progress"}</td>
                <td>{record.outcome}</td><td>{record.auditReference}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}