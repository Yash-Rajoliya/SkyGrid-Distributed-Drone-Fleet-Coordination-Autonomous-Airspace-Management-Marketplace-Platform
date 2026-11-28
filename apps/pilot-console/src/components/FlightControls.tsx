
import { useState } from "react";
import type { FlightMission, FlightTelemetry } from "../types/flight";
import type { PilotCommandType } from "../types/command";

interface Props {
  flight: FlightTelemetry;
  mission: FlightMission;
  onRequest: (type: PilotCommandType, reason: string) => Promise<void>;
}

export function FlightControls({ flight, mission, onRequest }: Props) {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  async function request(type: PilotCommandType) {
    const reason = window.prompt(`Reason for ${type.replaceAll("_", " ")}:`);
    if (!reason?.trim()) return;
    setBusy(true);
    setMessage("");
    try {
      await onRequest(type, reason.trim());
      setMessage("Request submitted. Verify the authoritative aircraft state before relying on the result.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Request failed.");
    } finally {
      setBusy(false);
    }
  }

  const stale = !flight.telemetryFresh;
  const blocked = busy || stale || flight.emergencyActive
    || flight.humanTakeoverActive || mission.safetyApproval !== "approved";

  return <section className="panel">
    <h2>Flight controls</h2>
    <p className="notice">Controls submit requests; they are not direct flight-control commands.</p>
    {stale && <p role="alert">Telemetry is stale. Normal control requests are disabled.</p>}
    {flight.emergencyActive && <p role="alert">Emergency state active. Follow the approved emergency procedure.</p>}
    {flight.humanTakeoverActive && <p>Human takeover is active. Autonomous actions must not override the pilot.</p>}
    {mission.safetyApproval !== "approved" && <p role="alert">Mission safety approval is not confirmed.</p>}
    <div className="button-row">
      <button disabled={blocked} onClick={() => request("hold_position")}>Request hold</button>
      <button disabled={blocked || mission.status !== "paused"} onClick={() => request("resume_mission")}>Request resume</button>
      <button disabled={busy || stale} onClick={() => request("return_to_home")}>Request return-to-home</button>
    </div>
    {message && <p role="status">{message}</p>}
  </section>;
}
