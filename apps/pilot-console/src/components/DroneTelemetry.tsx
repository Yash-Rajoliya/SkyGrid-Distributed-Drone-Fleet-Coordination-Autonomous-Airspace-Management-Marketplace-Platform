
import type { FlightTelemetry } from "../types/flight";

export function DroneTelemetry({ flight }: { flight: FlightTelemetry }) {
  const position = flight.position;
  const metrics: [string, string][] = [
    ["Flight state", flight.flightStatus],
    ["Autonomy", flight.autonomyMode.replaceAll("_", " ")],
    ["Battery", flight.batteryPercent == null ? "Unavailable" : `${flight.batteryPercent}%`],
    ["Link quality", flight.linkQualityPercent == null ? "Unavailable" : `${flight.linkQualityPercent}%`],
    ["Altitude", position ? `${position.altitudeM.toFixed(1)} m` : "Unavailable"],
    ["Speed", position?.speedMps == null ? "Unavailable" : `${position.speedMps.toFixed(1)} m/s`],
    ["Heading", position?.headingDegrees == null ? "Unavailable" : `${position.headingDegrees.toFixed(0)}°`],
    ["Telemetry", flight.telemetryFresh ? "Fresh" : "Stale / unknown"]
  ];

  return <section className="panel">
    <h2>Drone telemetry</h2>
    <div className="metric-grid">{metrics.map(([name, value]) =>
      <article className="metric-card" key={name}>
        <span className="muted">{name}</span><strong>{value}</strong>
      </article>)}</div>
    <p className="muted">Observed: {flight.observedAt}</p>
  </section>;
}
