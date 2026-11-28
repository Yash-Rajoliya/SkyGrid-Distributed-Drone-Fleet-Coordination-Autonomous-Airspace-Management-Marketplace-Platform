
import { useFleet } from "../hooks/useFleet";
import { useMission } from "../hooks/useMission";
import { useTelemetry } from "../hooks/useTelemetry";
import { FleetOverview } from "../components/FleetOverview";
import { FleetHealthPanel } from "../components/FleetHealthPanel";
import { MissionHealthPanel } from "../components/MissionHealthPanel";

export function DashboardPage({ regionId }: { regionId: string }) {
  const fleet = useFleet(regionId);
  const missions = useMission(regionId);
  const telemetry = useTelemetry(regionId);

  return <div className="page">
    <h1>Operations dashboard</h1>
    <p className="muted">Region: {regionId || "Not selected"}</p>
    {fleet.error && <p role="alert" className="notice">Fleet: {fleet.error}</p>}
    {fleet.loading && <p>Loading fleet…</p>}
    <FleetOverview drones={fleet.drones} />
    <div className="content-grid">
      <FleetHealthPanel drones={fleet.drones} />
      <MissionHealthPanel missions={missions.missions} />
      <section className="panel"><h2>Telemetry</h2>
        <p>WebSocket: {telemetry.connected ? "Connected" : "Disconnected"}</p>
        <p>Events in current view: {telemetry.events.length}</p>
        <p>Consumer lag: {telemetry.snapshot?.consumerLagMs ?? "Unavailable"}</p>
      </section>
    </div>
  </div>;
}
