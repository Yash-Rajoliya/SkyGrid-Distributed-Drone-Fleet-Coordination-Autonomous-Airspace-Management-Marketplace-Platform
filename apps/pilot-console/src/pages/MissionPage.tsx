
import type { FlightMission } from "../types/flight";

export function MissionPage({ mission }: { mission: FlightMission | null }) {
  if (!mission) return <div className="page"><h1>Mission</h1><p>Mission data unavailable.</p></div>;

  return <div className="page">
    <h1>Mission details</h1>
    <section className="panel">
      <p><strong>Mission ID:</strong> {mission.missionId}</p>
      <p><strong>Drone:</strong> {mission.droneId}</p>
      <p><strong>Region:</strong> {mission.regionId}</p>
      <p><strong>Status:</strong> {mission.status}</p>
      <p><strong>Safety approval:</strong> {mission.safetyApproval}</p>
      <p><strong>Updated:</strong> {mission.lastUpdatedAt}</p>
    </section>
    <section className="panel"><h2>Waypoints</h2>
      <ol>{mission.waypoints.map(w => <li key={w.id}>
        {w.position.latitude}, {w.position.longitude} · {w.position.altitudeM} m · {w.status}
      </li>)}</ol>
    </section>
  </div>;
}
