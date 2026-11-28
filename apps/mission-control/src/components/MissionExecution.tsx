import { useEffect, useState } from "react";
import type { MissionRecord } from "../types/mission";

export function MissionExecution(props: {
  mission: MissionRecord;
  onRequestValidation: () => Promise<void>;
  onRequestExecution: () => Promise<void>;
}) {
  const [busyAction, setBusyAction] = useState<"validate" | "execute" | null>(null);
  const [message, setMessage] = useState("");

  useEffect(() => {
    setBusyAction(null);
    setMessage("");
  }, [props.mission.id, props.mission.version, props.mission.status]);

  const busy = busyAction !== null;
  const m = props.mission;
  const hasRouteErrors = Boolean(m.validationErrors && m.validationErrors.length > 0);
  const terminalOrActive = ["active", "completed", "cancelled", "failed"].includes(m.status);

  const eligibleForRequest =
    !hasRouteErrors &&
    m.safetyStatus === "approved" &&
    m.airspaceReservationStatus === "reserved" &&
    m.assignedDroneIds.length > 0 &&
    !terminalOrActive;

  async function run(action: "validate" | "execute") {
    if (busy) return;
    if (action === "execute" && !eligibleForRequest) {
      setMessage("Execution prerequisites are not met.");
      return;
    }
    if (action === "execute") {
      const confirmed = window.confirm(
        "Request mission execution? This submits a request; it does not bypass server-side safety or authorization.",
      );
      if (!confirmed) return;
    }

    setBusyAction(action);
    setMessage("");
    try {
      if (action === "validate") {
        await props.onRequestValidation();
      } else {
        await props.onRequestExecution();
      }
      setMessage(
        `${action} request submitted. Mission state synchronized with backend.`,
      );
    } catch (e) {
      setMessage(e instanceof Error ? e.message : `${action} request failed.`);
    } finally {
      setBusyAction(null);
    }
  }

  return (
    <section className="panel">
      <h2>Mission execution</h2>
      <p>
        Status: <strong>{m.status}</strong>
      </p>
      <p>
        Safety: {m.safetyStatus} · Airspace: {m.airspaceReservationStatus}
      </p>
      <p>Assigned drones: {m.assignedDroneIds.length}</p>
      {hasRouteErrors && (
        <div role="alert" className="notice">
          <strong>Route / validation issues detected:</strong>
          <ul>
            {m.validationErrors!.map((err, idx) => (
              <li key={`${idx}-${err}`}>{err}</li>
            ))}
          </ul>
        </div>
      )}
      <button
        type="button"
        disabled={busy || terminalOrActive}
        onClick={() => run("validate")}
      >
        {busyAction === "validate" ? "Validating…" : "Request validation"}
      </button>
      <button
        type="button"
        disabled={busy || !eligibleForRequest}
        onClick={() => run("execute")}
      >
        {busyAction === "execute" ? "Submitting execution…" : "Request execution"}
      </button>
      {!eligibleForRequest && (
        <p className="muted">
          Execution request is disabled until route validation succeeds and all
          prerequisites are met. The server must independently re-evaluate all
          prerequisites.
        </p>
      )}
      {message && <p role="status">{message}</p>}
    </section>
  );
}