import { useCallback, useEffect, useState } from "react";
import { missionService } from "../services/mission";
import type { MissionRecord, MissionRequestResult } from "../types/mission";
import { MissionExecution } from "../components/MissionExecution";
import { DroneAssignment } from "../components/DroneAssignment";
import { AirspaceReservation } from "../components/AirspaceReservation";
import { AutonomyConfiguration } from "../components/AutonomyConfiguration";

export function MissionDetailsPage(props: {
  regionId: string;
  missionId: string;
}) {
  const [mission, setMission] = useState<MissionRecord | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const refresh = useCallback(
    async (signal?: AbortSignal) => {
      if (!props.regionId.trim() || !props.missionId.trim()) {
        setMission(null);
        return;
      }
      const result = await missionService.get(props.regionId, props.missionId, signal);
      if (!signal?.aborted) {
        setMission(result);
        setError("");
      }
    },
    [props.regionId, props.missionId],
  );

  useEffect(() => {
    const controller = new AbortController();
    setMission(null);
    setError("");
    setMessage("");
    setLoading(true);

    refresh(controller.signal)
      .catch(e => {
        if (!controller.signal.aborted) {
          setError(e instanceof Error ? e.message : "Mission unavailable");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [refresh]);

  async function applyAction(fn: () => Promise<MissionRecord | MissionRequestResult>) {
    setError("");
    const result = await fn();
    if (result && "mission" in result && result.mission) {
      setMission(result.mission);
    } else if (result && "id" in result && "version" in result) {
      setMission(result);
    }
    setMessage(
      result && "status" in result && result.status
        ? `Status: ${result.status}${result.requestId ? ` (Ref: ${result.requestId})` : ""}`
        : "Mission state updated.",
    );
    await refresh();
  }

  if (loading && !mission) {
    return (
      <div className="page">
        <h1>Mission details</h1>
        <p role="status">Loading mission details…</p>
      </div>
    );
  }

  if (!mission) {
    return (
      <div className="page">
        <h1>Mission details</h1>
        {error && (
          <p role="alert" className="notice">
            {error}
          </p>
        )}
        <p>Mission data unavailable.</p>
      </div>
    );
  }

  const isLocked = ["active", "completed", "cancelled"].includes(mission.status);
  const candidateIds = mission.availableDrones
    ? mission.availableDrones.map(d => d.id)
    : mission.assignedDroneIds;

  return (
    <div className="page">
      <h1>{mission.name}</h1>
      {error && (
        <p role="alert" className="notice">
          {error}
        </p>
      )}
      {message && <p role="status">{message}</p>}
      <section className="panel">
        <p>
          ID: {mission.id} · Region: {mission.regionId}
        </p>
        <p>
          Status: {mission.status} · Priority: {mission.priority}
        </p>
        <p>
          Version: {mission.version} · Updated: {mission.updatedAt}
        </p>
        <p>
          Safety: {mission.safetyStatus} · Airspace: {mission.airspaceReservationStatus}
        </p>
      </section>
      <DroneAssignment
        assignedDroneIds={mission.assignedDroneIds}
        availableDroneIds={candidateIds}
        availableDrones={mission.availableDrones}
        disabled={isLocked}
        onRequestAssignment={ids =>
          applyAction(() =>
            missionService.requestAssignment(props.regionId, mission.id, ids),
          ).then(() => undefined)
        }
      />
      <AirspaceReservation
        status={mission.airspaceReservationStatus}
        onRequest={() =>
          applyAction(() =>
            missionService.requestAirspaceReservation(props.regionId, mission.id),
          ).then(() => undefined)
        }
      />
      <AutonomyConfiguration
        mode={mission.autonomyMode}
        humanApprovalRequired={mission.humanApprovalRequired}
        takeoverActive={false}
        emergencyActive={false}
        onSubmit={async (mode, humanApprovalRequired) => {
          await applyAction(() =>
            missionService.updateDraft(props.regionId, mission.id, mission.version, {
              autonomyMode: mode,
              humanApprovalRequired,
            }),
          );
        }}
      />
      <MissionExecution
        mission={mission}
        onRequestValidation={() =>
          applyAction(() =>
            missionService.requestValidation(props.regionId, mission.id),
          ).then(() => undefined)
        }
        onRequestExecution={() =>
          applyAction(() =>
            missionService.requestExecution(props.regionId, mission.id),
          ).then(() => undefined)
        }
      />
    </div>
  );
}