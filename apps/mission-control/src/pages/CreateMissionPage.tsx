import { useState } from "react";
import { MissionPlanner } from "../components/MissionPlanner";
import { RouteEditor } from "../components/RouteEditor";
import { missionService } from "../services/mission";
import type {
  Coordinate,
  MissionDraftInput,
  MissionWaypoint,
} from "../types/mission";
import type { MissionPlannerValues } from "../components/MissionPlanner";

const defaultOrigin: Coordinate = { latitude: 0, longitude: 0, altitudeM: 50 };
const defaultDestination: Coordinate = { latitude: 0.001, longitude: 0.001, altitudeM: 50 };

function isValidCoordinate(p: Coordinate): boolean {
  return (
    Number.isFinite(p.latitude) &&
    p.latitude >= -90 &&
    p.latitude <= 90 &&
    Number.isFinite(p.longitude) &&
    p.longitude >= -180 &&
    p.longitude <= 180 &&
    Number.isFinite(p.altitudeM) &&
    p.altitudeM >= -500 &&
    p.altitudeM <= 50000
  );
}

export function CreateMissionPage({ regionId }: { regionId: string }) {
  const [origin, setOrigin] = useState<Coordinate>({ ...defaultOrigin });
  const [destination, setDestination] = useState<Coordinate>({ ...defaultDestination });
  const [waypoints, setWaypoints] = useState<MissionWaypoint[]>([]);
  const [createdId, setCreatedId] = useState("");
  const [error, setError] = useState("");

  function updateRoute(value: {
    origin: Coordinate;
    destination: Coordinate;
    waypoints: MissionWaypoint[];
  }) {
    setError("");
    setOrigin(value.origin);
    setDestination(value.destination);
    setWaypoints(value.waypoints);
  }

  async function create(values: MissionPlannerValues) {
    setError("");
    if (!regionId.trim()) {
      const msg = "Select a valid region before creating a mission draft.";
      setError(msg);
      throw new Error(msg);
    }
    if (!isValidCoordinate(origin) || !isValidCoordinate(destination)) {
      const msg = "Origin and destination coordinates must be valid before submitting.";
      setError(msg);
      throw new Error(msg);
    }

    const input: MissionDraftInput = {
      regionId: regionId.trim(),
      ...values,
      origin,
      destination,
      waypoints,
    };
    try {
      const result = await missionService.create(input);
      setCreatedId(result.id);
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Failed to create mission draft.";
      setError(msg);
      throw err;
    }
  }

  return (
    <div className="page">
      <h1>Create mission</h1>
      <p className="notice">
        Creating a draft does not approve the route, reserve airspace, assign a drone,
        or authorize execution.
      </p>
      <RouteEditor
        origin={origin}
        destination={destination}
        waypoints={waypoints}
        onChange={updateRoute}
      />
      <MissionPlanner onSubmit={create} />
      {error && (
        <p role="alert" className="notice">
          {error}
        </p>
      )}
      {createdId && <p role="status">Mission draft created: {createdId}</p>}
    </div>
  );
}