
import type { AirspaceZone } from "../types/airspace";

export function AirspaceMap({ zones }: { zones: AirspaceZone[] }) {
  return <section className="panel">
    <h2>Airspace zones</h2>
    <p className="muted">This inventory is not a navigational chart. Use the authoritative airspace service for operational decisions.</p>
    <div className="table-wrap"><table>
      <thead><tr><th>Zone</th><th>Type</th><th>Altitude band</th><th>Active</th><th>Boundary points</th></tr></thead>
      <tbody>{zones.map(z => <tr key={z.id}>
        <td>{z.name}</td><td>{z.kind}</td>
        <td>{z.minAltitudeM}–{z.maxAltitudeM} m</td>
        <td>{z.active ? "Yes" : "No"}</td><td>{z.boundary.length}</td>
      </tr>)}</tbody>
    </table></div>
    {zones.length === 0 && <p>No airspace zones returned by the service.</p>}
  </section>;
}
