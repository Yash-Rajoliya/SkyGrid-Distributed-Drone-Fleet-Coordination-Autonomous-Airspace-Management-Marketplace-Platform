import RegionalHealth from "../components/RegionalHealth";
import ServiceHealth from "../components/ServiceHealth";
import IncidentTimeline from "../components/IncidentTimeline";

export default function OperationsDashboardPage() {
  return (
    <>
      <h1>Operations overview</h1>
      <p className="muted">Regional service health, platform availability, and active incidents.</p>
      <div className="notice">
        This is an observability surface, not a command plane. Restart, failover, replay, or scaling actions must go through authenticated runbooks and backend safeguards.
      </div>
      <RegionalHealth />
      <ServiceHealth />
      <IncidentTimeline />
    </>
  );
}