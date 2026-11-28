
import { EmergencyControls } from "../components/EmergencyControls";

export function EmergencyPage(props: {
  droneId: string;
  emergencyActive: boolean;
  onRequest: (reason: string) => Promise<void>;
}) {
  return <div className="page">
    <h1>Emergency response</h1>
    <section className="panel">
      <p>Follow the organization’s approved emergency checklist and the applicable aircraft operating procedure.</p>
      <p>Do not assume a request succeeded unless the authoritative service confirms it.</p>
    </section>
    <EmergencyControls droneId={props.droneId} active={props.emergencyActive}
      onRequest={props.onRequest} />
  </div>;
}
