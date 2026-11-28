import { useEffect, useState } from "react";
import { operationsApi, type RunbookRecord } from "../services/api";

export default function RunbooksPage() {
  const [items, setItems] = useState<RunbookRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    operationsApi.runbooks()
      .then((data) => { if (active) setItems(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Unable to load runbooks");
      });
    return () => { active = false; };
  }, []);

  return (
    <>
      <h1>Runbooks</h1>
      <p className="muted">Reference operational procedures maintained by the platform team.</p>
      <div className="notice">
        Runbook links are references, not authorization to execute a procedure. Verify incident scope, approval requirements, and rollback steps.
      </div>
      <section className="panel">
        {error && <p className="error">{error}</p>}
        <div className="table-wrap">
          <table>
            <thead><tr><th>Title</th><th>Category</th><th>Last reviewed</th><th>Reference</th></tr></thead>
            <tbody>
              {items.map((item) => (
                <tr key={item.id}>
                  <td>{item.title}</td><td>{item.category}</td>
                  <td>{new Date(item.reviewedAt).toLocaleDateString()}</td>
                  <td><a href={item.url} target="_blank" rel="noreferrer">Open runbook</a></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </>
  );
}