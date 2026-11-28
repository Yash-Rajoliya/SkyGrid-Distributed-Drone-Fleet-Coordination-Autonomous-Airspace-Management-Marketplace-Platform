
import type { Mission } from "../types/mission";

export function MissionHealthPanel({ missions }: { missions: Mission[] }) {
  const active = missions.filter(m => ["active", "assigned", "planned"].includes(m.status));
  const unknownSafety = active.filter(m => m.safetyStatus !== "approved");
  return <section className="panel">
    <h2>Mission health</h2>
    <div className="split list-item"><span>Active/planned missions</span><strong>{active.length}</strong></div>
    <div className="split list-item"><span>Safety not confirmed approved</span><strong>{unknownSafety.length}</strong></div>
    <p className="muted">A UI status is not a substitute for live server-side safety checks.</p>
  </section>;
}
