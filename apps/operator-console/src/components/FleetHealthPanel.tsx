
import type { Drone } from "../types/drone";

export function FleetHealthPanel({ drones }: { drones: Drone[] }) {
  const counts = {
    Healthy: drones.filter(d => d.health === "healthy").length,
    Degraded: drones.filter(d => d.health === "degraded").length,
    Critical: drones.filter(d => d.health === "critical").length,
    Unknown: drones.filter(d => d.health === "unknown").length
  };
  return <section className="panel"><h2>Fleet health</h2>
    {Object.entries(counts).map(([name, value]) =>
      <div className="split list-item" key={name}><span>{name}</span><strong>{value}</strong></div>)}
  </section>;
}
