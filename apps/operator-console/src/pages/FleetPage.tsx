
import { useFleet } from "../hooks/useFleet";
import { FleetOverview } from "../components/FleetOverview";
import { DroneMap } from "../components/DroneMap";

export function FleetPage({ regionId }: { regionId: string }) {
  const { drones, loading, error } = useFleet(regionId);
  return <div className="page"><h1>Fleet</h1>
    {loading && <p>Loading fleet…</p>}
    {error && <p role="alert" className="notice">{error}</p>}
    <FleetOverview drones={drones} /><DroneMap drones={drones} />
    <section className="panel"><h2>Drone inventory</h2>
      <div className="table-wrap"><table><thead><tr>
        <th>Name</th><th>ID</th><th>Status</th><th>Battery</th><th>Health</th><th>Mode</th>
      </tr></thead><tbody>{drones.map(d => <tr key={d.id}>
        <td>{d.name}</td><td>{d.id}</td><td>{d.status}</td>
        <td>{d.batteryPercent}%</td><td>{d.health}</td><td>{d.autonomyMode}</td>
      </tr>)}</tbody></table></div>
    </section>
  </div>;
}
