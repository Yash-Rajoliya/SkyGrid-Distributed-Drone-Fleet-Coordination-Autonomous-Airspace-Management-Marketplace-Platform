import IncidentTimeline from "../components/IncidentTimeline";

export default function IncidentsPage() {
  return (
    <>
      <h1>Incidents</h1>
      <p className="muted">Operational incident history and current status.</p>
      <IncidentTimeline />
    </>
  );
}