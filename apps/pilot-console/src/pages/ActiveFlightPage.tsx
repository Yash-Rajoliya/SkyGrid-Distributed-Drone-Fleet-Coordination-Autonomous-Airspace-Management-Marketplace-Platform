
import { useState } from "react";
import type { FlightMission, FlightTelemetry } from "../types/flight";
import type { PilotCommandType } from "../types/command";
import { FlightControls } from "../components/FlightControls";
import { DroneTelemetry } from "../components/DroneTelemetry";
import { RouteGuidance } from "../components/RouteGuidance";
import { TakeoverControl } from "../components/TakeoverControl";
import { EmergencyControls } from "../components/EmergencyControls";

export function ActiveFlightPage(props: {
  flight: FlightTelemetry | null;
  mission: FlightMission | null;
  onRequest: (type: PilotCommandType, reason: string) => Promise<void>;
}) {
  const [message, setMessage] = useState("");
  if (!props.flight || !props.mission) {
    return <div className="page"><h1>Active flight</h1>
      <p className="notice">Flight or mission state unavailable. Control actions are not available.</p>
    </div>;
  }

  const flight = props.flight;
  const mission = props.mission;
  const request = (type: PilotCommandType, reason: string) => props.onRequest(type, reason);

  return <div className="page">
    <h1>Active flight</h1>
    {message && <p role="status">{message}</p>}
    <DroneTelemetry flight={flight} />
    <RouteGuidance mission={mission} />
    <FlightControls flight={flight} mission={mission} onRequest={request} />
    <TakeoverControl droneId={flight.droneId} active={flight.humanTakeoverActive}
      disabled={!flight.telemetryFresh || flight.emergencyActive}
      onRequest={reason => request("request_takeover", reason)} />
    <EmergencyControls droneId={flight.droneId} active={flight.emergencyActive}
      onRequest={reason => request("request_emergency_action", reason)} />
  </div>;
}
