import type { Drone } from "../types/drone";

export function FleetOverview({ drones }: { drones: Drone[] }) {
  const count = (status: Drone["status"]) => drones.filter(d => d.status === status).length;
  const disconnectedCount = drones.filter(
    d => d.status === "disconnected" || d.status === "offline",
  ).length;

  const metrics: Array<[string, number]> = [
    ["Total drones", drones.length],
    ["Available", count("available")],
    ["In flight", count("in_flight")],
    ["Emergency", count("emergency")],
    ["Disconnected", disconnectedCount],
  ];

  return (
    <section className="metric-grid">
      {metrics.map(([label, value]) => (
        <article className="metric-card" key={label}>
          <span className="muted">{label}</span>
          <strong>{value}</strong>
        </article>
      ))}
    </section>
  );
}