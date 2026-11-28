
import { useState } from "react";
import type { MissionRecord } from "../types/mission";

export function MissionExecution(props: {
  mission: MissionRecord;
  onRequestValidation: () => Promise<void>;
  onRequestExecution: () => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  async function run(action: "validate" | "execute") {
    if (busy) return;
    if (action === "execute") {
      const confirmed = window.confirm(
        "Request mission execution? This submits a request; it does not bypass server-side safety or authorization."
      );
      if (!confirmed) return;
    }
    setBusy(true);
    setMessage("");
    try {
      if (action === "validate") await props.onRequestValidation();
      else await props.onRequestExecution();
      setMessage(`${action} request submitted. Refresh mission state to confirm the authoritative result.`);
    } catch (e) {
      setMessage(e instanceof Error ? e.message : `${action} request failed.`);
    } finally { setBusy(false); }
  }

  const m = props.mission;
  const eligibleForRequest = m.safetyStatus === "approved"
    && m.airspaceReservationStatus === "reserved"
    && m.assignedDroneIds.length > 0
    && !["active", "completed", "cancelled"].includes(m.status);

  return <section className="panel">
    <h2>Mission execution</h2>
    <p>Status: <strong>{m.status}</strong></p>
    <p>Safety: {m.safetyStatus} · Airspace: {m.airspaceReservationStatus}</p>
    <p>Assigned drones: {m.assignedDroneIds.length}</p>
    <button disabled={busy} onClick={() => run("validate")}>Request validation</button>
    <button disabled={busy || !eligibleForRequest} onClick={() => run("execute")}>Request execution</button>
    {!eligibleForRequest && <p className="muted">Execution request is disabled until the displayed prerequisites are met. The server must independently re-evaluate all prerequisites.</p>}
    {message && <p role="status">{message}</p>}
  </section>;
}
