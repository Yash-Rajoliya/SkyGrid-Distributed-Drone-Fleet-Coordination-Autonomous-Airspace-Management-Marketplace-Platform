
import type { Drone } from "../types/drone";

export function DroneMap({ drones }: { drones: Drone[] }) {
  const located = drones.filter(d => d.position);
  return <section className="panel">
    <h2>Drone positions</h2>
    <p className="muted">Coordinate list · Connect an approved mapping provider for a geographic map.</p>
    {located.length === 0 ? <p>No position data available.</p> :
      <div className="table-wrap"><table>
        <thead><tr><th>Drone</th><th>Latitude</th><th>Longitude</th><th>Altitude</th><th>State</th></tr></thead>
        <tbody>{located.map(d => <tr key={d.id}>
          <td>{d.name}</td><td>{d.position!.latitude.toFixed(5)}</td>
          <td>{d.position!.longitude.toFixed(5)}</td>
          <td>{d.position!.altitudeM ?? "—"} m</td><td>{d.status}</td>
        </tr>)}</tbody>
      </table></div>}
  </section>;
}
