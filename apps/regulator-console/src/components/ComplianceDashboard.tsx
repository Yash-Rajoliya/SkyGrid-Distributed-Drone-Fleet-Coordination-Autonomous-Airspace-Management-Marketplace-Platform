import { useEffect, useState } from "react";
import { regulatorApi, type ComplianceRecord } from "../services/api";

export default function ComplianceDashboard() {
  const [records, setRecords] = useState<ComplianceRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    regulatorApi.compliance()
      .then((data) => { if (active) setRecords(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Unable to load compliance");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <h2>Compliance checks</h2>
      {error && <p className="error">{error}</p>}
      <div className="grid">
        {(["compliant", "review", "non_compliant", "unknown"] as const).map((status) => (
          <div key={status} className="panel">
            <div className="muted">{status.replace("_", " ")}</div>
            <div className="metric">{records.filter((r) => r.status === status).length}</div>
          </div>
        ))}
      </div>
      <div className="table-wrap">
        <table>
          <thead><tr><th>Record</th><th>Category</th><th>Subject</th><th>Region</th><th>Status</th><th>Summary</th></tr></thead>
          <tbody>
            {records.map((record) => (
              <tr key={record.id}>
                <td>{record.id}</td><td>{record.category}</td><td>{record.subjectId}</td>
                <td>{record.regionId}</td><td>{record.status}</td><td>{record.summary}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}