export interface SafetyCheck {
  id: string;
  name: string;
  status: "pass" | "fail" | "unknown" | "warning";
  detail: string;
}

export function SafetyPanel({ checks }: { checks: SafetyCheck[] }) {
  return (
    <section className="panel">
      <h2>Safety checks</h2>
      <p className="notice">
        Display only. This panel does not authorize commands or determine flight safety.
      </p>
      {checks.map(c => (
        <div className="list-item split" key={c.id}>
          <div>
            <strong>{c.name}</strong>
            <p className="muted">{c.detail}</p>
          </div>
          <span className={`status status-${c.status}`}>{c.status}</span>
        </div>
      ))}
      {checks.length === 0 && <p>Safety assessment data unavailable.</p>}
    </section>
  );
}