import type { Mission } from "../types/mission";

const MISSION_STATUSES: Mission["status"][] = [
  "pending_approval",
  "planned",
  "assigned",
  "active",
  "paused",
  "completed",
  "failed",
];

export function MissionBoard({ missions }: { missions: Mission[] }) {
  return (
    <div className="board-grid">
      {MISSION_STATUSES.map(status => {
        const items = missions.filter(m => m.status === status);
        return (
          <section className="panel board-column" key={status}>
            <h3>
              {status.replaceAll("_", " ")} <span className="pill">{items.length}</span>
            </h3>
            {items.map(m => (
              <article className="mission-card" key={m.id}>
                <strong>{m.id}</strong>
                <p>Priority: {m.priority}</p>
                <p>Safety: {m.safetyStatus}</p>
                <small>{m.assignedDroneIds.length} drone(s) assigned</small>
              </article>
            ))}
            {items.length === 0 && <p className="muted">No missions</p>}
          </section>
        );
      })}
    </div>
  );
}