
import type { FlightMission } from "../types/flight";

export function RouteGuidance({ mission }: { mission: FlightMission }) {
  return <section className="panel">
    <h2>Route guidance</h2>
    <p>Mission: {mission.missionId}</p>
    <p>Safety approval: <strong>{mission.safetyApproval}</strong></p>
    <p className="notice">This waypoint list is informational and is not a substitute for onboard guidance or authoritative route validation.</p>
    {mission.waypoints.length === 0 && <p>No route waypoints available.</p>}
    <ol>{mission.waypoints.map((waypoint, index) =>
      <li key={waypoint.id} className="list-item">
        <strong>Waypoint {index + 1}</strong> — {waypoint.status}
        <p>{waypoint.position.latitude.toFixed(5)}, {waypoint.position.longitude.toFixed(5)}</p>
        <p>Altitude: {waypoint.position.altitudeM} m</p>
        <small>ETA: {waypoint.estimatedArrival ?? "Unavailable"}</small>
      </li>)}</ol>
  </section>;
}
