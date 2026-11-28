import type { Drone } from "../types/drone";

function formatCoord(value: number | undefined): string {
  return typeof value === "number" && Number.isFinite(value) ? value.toFixed(5) : "—";
}

function formatAltitude(value: number | null | undefined): string {
  return typeof value === "number" && Number.isFinite(value) ? `${value.toFixed(1)} m` : "—";
}

export function DroneMap({ drones }: { drones: Drone[] }) {
  const located = drones.filter(
    d =>
      d.position &&
      typeof d.position.latitude === "number" &&
      Number.isFinite(d.position.latitude) &&
      typeof d.position.longitude === "number" &&
      Number.isFinite(d.position.longitude),
  );

  return (
    <section className="panel">
      <h2>Drone positions</h2>
      <p className="muted">Coordinate list · Connect an approved mapping provider for a geographic map.</p>
      {located.length === 0 ? (
        <p>No position data available.</p>
      ) : (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Drone</th>
                <th>Latitude</th>
                <th>Longitude</th>
                <th>Altitude</th>
                <th>State</th>
              </tr>
            </thead>
            <tbody>
              {located.map(d => {
                const isDisconnected = d.status === "disconnected" || d.status === "offline";
                return (
                  <tr key={d.id} className={isDisconnected ? "row-muted" : undefined}>
                    <td>{d.name || d.id}</td>
                    <td>{formatCoord(d.position?.latitude)}</td>
                    <td>{formatCoord(d.position?.longitude)}</td>
                    <td>{formatAltitude(d.position?.altitudeM)}</td>
                    <td>
                      <span className={`status status-${d.status}`}>{d.status}</span>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}