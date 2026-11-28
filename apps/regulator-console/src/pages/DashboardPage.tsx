import AirspaceOverview from "../components/AirspaceOverview";
import SafetyIncidents from "../components/SafetyIncidents";
import ComplianceDashboard from "../components/ComplianceDashboard";

export default function DashboardPage() {
  return (
    <>
      <h1>Regulatory overview</h1>
      <p className="muted">Regional flight activity, compliance status, and safety events.</p>
      <div className="notice">
        This console presents reported records. Use the backend audit system as the authoritative evidence source.
      </div>
      <AirspaceOverview />
      <div className="grid">
        <ComplianceDashboard />
        <SafetyIncidents />
      </div>
    </>
  );
}