import { useTelemetry } from "../hooks/useTelemetry";
import { useWebSocket } from "../hooks/useWebSocket";

export function TelemetryPage({ regionId }: { regionId: string }) {
  const state = useTelemetry(regionId);
  const ws = useWebSocket(regionId);

  return (
    <div className="page">
      <h1>Telemetry</h1>
      <section className="metric-grid">
        <article className="metric-card">
          <span>Events/sec</span>
          <strong>{state.snapshot?.eventsPerSecond ?? "—"}</strong>
        </article>
        <article className="metric-card">
          <span>Consumer lag</span>
          <strong>{state.snapshot?.consumerLagMs ?? "—"}</strong>
        </article>
        <article className="metric-card">
          <span>Connected drones</span>
          <strong>{state.snapshot?.connectedDrones ?? "—"}</strong>
        </article>
        <article className="metric-card">
          <span>WebSocket</span>
          <strong>{ws.connected ? "Live" : "Offline"}</strong>
        </article>
      </section>
      {state.error && (
        <p role="alert" className="notice">
          {state.error}
        </p>
      )}
      <section className="panel">
        <h2>Recent events</h2>
        {state.events.length === 0 ? (
          <p className="muted">No telemetry events available.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Time</th>
                  <th>Drone</th>
                  <th>Type</th>
                  <th>Battery</th>
                  <th>Position</th>
                </tr>
              </thead>
              <tbody>
                {state.events.map(e => (
                  <tr key={e.eventId}>
                    <td>{e.timestamp}</td>
                    <td>{e.droneId}</td>
                    <td>{e.eventType}</td>
                    <td>{e.batteryPercent == null ? "—" : `${e.batteryPercent}%`}</td>
                    <td>
                      {e.position &&
                      Number.isFinite(e.position.latitude) &&
                      Number.isFinite(e.position.longitude)
                        ? `${e.position.latitude.toFixed(5)}, ${e.position.longitude.toFixed(5)}`
                        : "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}