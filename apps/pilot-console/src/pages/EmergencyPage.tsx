import { useState } from "react";
import { EmergencyControls } from "../components/EmergencyControls";

export function EmergencyPage(props: {
  droneId: string;
  emergencyActive: boolean;
  onRequest: (reason: string) => Promise<void>;
}) {
  const [statusMessage, setStatusMessage] = useState("");

  async function handleEmergencyRequest(reason: string) {
    setStatusMessage("");
    try {
      await props.onRequest(reason);
      setStatusMessage(
        "Emergency request acknowledged by backend. Confirm execution from authoritative state.",
      );
    } catch (err) {
      setStatusMessage(
        err instanceof Error ? err.message : "Emergency request failed.",
      );
      throw err;
    }
  }

  return (
    <div className="page">
      <h1>Emergency response</h1>
      <section className="panel">
        <p>
          Follow the organization’s approved emergency checklist and the applicable
          aircraft operating procedure.
        </p>
        <p>
          Do not assume a request succeeded unless the authoritative service confirms
          it.
        </p>
        {statusMessage && <p role="status">{statusMessage}</p>}
      </section>
      <EmergencyControls
        droneId={props.droneId}
        active={props.emergencyActive}
        onRequest={handleEmergencyRequest}
      />
    </div>
  );
}