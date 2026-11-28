import { useEffect, useState } from "react";
import { regulatorApi, type RegulatoryReport } from "../services/api";

export default function RegulatoryReports() {
  const [reports, setReports] = useState<RegulatoryReport[]>([]);
  const [start, setStart] = useState("");
  const [end, setEnd] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      setError("");
      setReports(await regulatorApi.reports());
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to load reports");
    }
  }

  useEffect(() => { void load(); }, []);

  async function createReport() {
    if (!start || !end || start > end) {
      setError("Choose a valid start and end date.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      await regulatorApi.createReport(start, end);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Report request failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="panel">
      <h2>Regulatory reports</h2>
      <p className="muted">Report generation is asynchronous and must be authorized by the backend.</p>
      <div className="toolbar">
        <label>Start date <input type="date" value={start} onChange={(e) => setStart(e.target.value)} /></label>
        <label>End date <input type="date" value={end} onChange={(e) => setEnd(e.target.value)} /></label>
        <button disabled={busy} onClick={() => void createReport()}>
          {busy ? "Requesting…" : "Generate report"}
        </button>
        <button disabled={busy} onClick={() => void load()}>Refresh</button>
      </div>
      {error && <p className="error">{error}</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Report</th><th>Period</th><th>Status</th><th>Created</th><th>Artifact</th></tr></thead>
          <tbody>
            {reports.map((report) => (
              <tr key={report.id}>
                <td>{report.title}</td>
                <td>{report.periodStart} – {report.periodEnd}</td>
                <td>{report.status}</td>
                <td>{new Date(report.createdAt).toLocaleString()}</td>
                <td>
                  {report.status === "available" && report.downloadUrl
                    ? <a href={report.downloadUrl} target="_blank" rel="noreferrer">Open report</a>
                    : "Not available"}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}