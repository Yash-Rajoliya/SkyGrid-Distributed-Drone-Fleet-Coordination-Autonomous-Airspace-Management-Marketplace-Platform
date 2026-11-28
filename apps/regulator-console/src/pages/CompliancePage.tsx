import ComplianceDashboard from "../components/ComplianceDashboard";
import FlightAudit from "../components/FlightAudit";
import SafetyIncidents from "../components/SafetyIncidents";

export default function CompliancePage() {
  return (
    <>
      <h1>Compliance and audit</h1>
      <p className="muted">Review compliance findings, flight records, and incident evidence.</p>
      <ComplianceDashboard />
      <FlightAudit />
      <SafetyIncidents />
    </>
  );
}