
import { useEffect, useState } from "react";
import { missionService } from "../services/mission";
import type { MissionRecord } from "../types/mission";
import { MissionExecution } from "../components/MissionExecution";
import { DroneAssignment } from "../components/DroneAssignment";
import { AirspaceReservation } from "../components/AirspaceReservation";
import { AutonomyConfiguration } from "../components/AutonomyConfiguration";

export function MissionDetailsPage(props: {
  regionId: string;
  missionId: string;
}) {
  const [mission, setMission] = useState<MissionRecord | null>(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  async function refresh(signal?: AbortSignal) {
    const result = await missionService.get(props.regionId, props.missionId, signal);
    setMission(result);
  }

  useEffect(() => {
    const controller = new AbortController();
    refresh(controller.signal).catch(e => {
      if (!controller.signal.aborted) setError(e instanceof Error ? e.message : "Mission unavailable");
    });
    return () => controller.abort();
  }, [props.regionId, props.missionId]);

  async function action(fn: () => Promise<unknown>) {
    const result = await fn();
    setMessage(JSON.stringify(result));
    await refresh();
  }

  if (!mission) return <div className="page">
    <h1>Mission details</h1>
    {error && <p role="alert" className="notice">{error}</p>}
    <p>Mission data unavailable.</p>
  </div>;

  return <div className="page">
    <h1>{mission.name}</h1>
    {error && <p role="alert" className="notice">{error}</p>}
    {message && <p role="status">{message}</p>}
    <section className="panel">
      <p>ID: {mission.id} · Region: {mission.regionId}</p>
      <p>Status: {mission.status} · Priority: {mission.priority}</p>
      <p>Version: {mission.version} · Updated: {mission.updatedAt}</p>
      <p>Safety: {mission.safetyStatus} · Airspace: {mission.airspaceReservationStatus}</p>
    </section>
    <DroneAssignment assignedDroneIds={mission.assignedDroneIds}
      availableDroneIds={mission.assignedDroneIds}
      onRequestAssignment={ids => action(() => missionService.requestAssignment(props.regionId, mission.id, ids)).then(() => undefined)} />
    <AirspaceReservation status={mission.airspaceReservationStatus}
      onRequest={() => action(() => missionService.requestAirspaceReservation(props.regionId, mission.id)).then(() => undefined)} />
    <AutonomyConfiguration mode={mission.autonomyMode}
      humanApprovalRequired={mission.humanApprovalRequired}
      takeoverActive={false} emergencyActive={false}
      onSubmit={async (mode, humanApprovalRequired) => {
        await action(() => missionService.updateDraft(props.regionId, mission.id, mission.version, {
          autonomyMode: mode, humanApprovalRequired
        }));
      }} />
    <MissionExecution mission={mission}
      onRequestValidation={() => action(() => missionService.requestValidation(props.regionId, mission.id)).then(() => undefined)}
      onRequestExecution={() => action(() => missionService.requestExecution(props.regionId, mission.id)).then(() => undefined)} />
  </div>;
}
