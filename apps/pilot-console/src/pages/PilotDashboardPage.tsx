
import type { FlightMission, FlightTelemetry, OperationalWarning } from "../types/flight";
import { DroneTelemetry } from "../components/DroneTelemetry";
import { AirspaceWarnings } from "../components/AirspaceWarnings";
import { WeatherWarnings } from "../components/WeatherWarnings";

export function PilotDashboardPage(props: {
  flight: FlightTelemetry | null;
  mission: FlightMission | null;
  warnings: OperationalWarning[];
  error: string | null;
}) {
  return <div className="page">
    <h1>Pilot dashboard</h1>
    {props.error && <p className="notice" role="alert">{props.error}</p>}
    {!props.flight && <section className="panel"><p>Flight telemetry is unavailable. No live flight state is assumed.</p></section>}
    {props.flight && <DroneTelemetry flight={props.flight} />}
    <div className="content-grid">
      <AirspaceWarnings warnings={props.warnings} />
      <WeatherWarnings warnings={props.warnings} />
    </div>
    {props.mission && <section className="panel">
      <h2>Current mission</h2>
      <p>{props.mission.missionId} · {props.mission.status}</p>
      <p>Safety approval: {props.mission.safetyApproval}</p>
    </section>}
  </div>;
}
