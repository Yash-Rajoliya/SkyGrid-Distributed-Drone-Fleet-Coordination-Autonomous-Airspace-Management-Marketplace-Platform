import { useEffect, useRef, useState } from "react";
import type { FlightMission, FlightTelemetry } from "../types/flight";
import type { PilotCommandType } from "../types/command";

interface Props {
  flight: FlightTelemetry;
  mission: FlightMission;
  onRequest: (type: PilotCommandType, reason: string) => Promise<void>;
}

export function FlightControls({ flight, mission, onRequest }: Props) {
  const [pendingType, setPendingType] = useState<PilotCommandType | null>(null);
  const [message, setMessage] = useState("");
  const inFlightRef = useRef(false);

  useEffect(() => {
    setMessage("");
    setPendingType(null);
    inFlightRef.current = false;
  }, [flight.droneId, mission.id]);

  const busy = pendingType !== null;
  const stale = !flight.telemetryFresh;
  const blocked =
    busy ||
    stale ||
    flight.emergencyActive ||
    flight.humanTakeoverActive ||
    mission.safetyApproval !== "approved";

  async function request(type: PilotCommandType) {
    if (inFlightRef.current) return;
    if (type === "return_to_home" && (busy || stale)) return;
    if (type !== "return_to_home" && blocked) return;

    const reason = window.prompt(`Reason for ${type.replaceAll("_", " ")} (min 4 chars):`);
    if (!reason || reason.trim().length < 4) {
      if (reason !== null) {
        setMessage("Please enter a reason of at least 4 characters.");
      }
      return;
    }

    inFlightRef.current = true;
    setPendingType(type);
    setMessage("");
    try {
      await onRequest(type, reason.trim());
      setMessage(
        "Request acknowledged by service. Verify authoritative aircraft state before relying on the result.",
      );
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Request failed.");
    } finally {
      inFlightRef.current = false;
      setPendingType(null);
    }
  }

  return (
    <section className="panel">
      <h2>Flight controls</h2>
      <p className="notice">
        Controls submit requests; they are not direct flight-control commands.
      </p>
      {stale && (
        <p role="alert">Telemetry is stale. Normal control requests are disabled.</p>
      )}
      {flight.emergencyActive && (
        <p role="alert">Emergency state active. Follow the approved emergency procedure.</p>
      )}
      {flight.humanTakeoverActive && (
        <p>Human takeover is active. Autonomous actions must not override the pilot.</p>
      )}
      {mission.safetyApproval !== "approved" && (
        <p role="alert">Mission safety approval is not confirmed.</p>
      )}
      <div className="button-row">
        <button disabled={blocked} onClick={() => request("hold_position")}>
          {pendingType === "hold_position" ? "Submitting hold…" : "Request hold"}
        </button>
        <button
          disabled={blocked || mission.status !== "paused"}
          onClick={() => request("resume_mission")}
        >
          {pendingType === "resume_mission" ? "Submitting resume…" : "Request resume"}
        </button>
        <button disabled={busy || stale} onClick={() => request("return_to_home")}>
          {pendingType === "return_to_home" ? "Submitting RTH…" : "Request return-to-home"}
        </button>
      </div>
      {message && <p role="status">{message}</p>}
    </section>
  );
}