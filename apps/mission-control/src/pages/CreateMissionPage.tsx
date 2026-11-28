
import { useState } from "react";
import { MissionPlanner } from "../components/MissionPlanner";
import { RouteEditor } from "../components/RouteEditor";
import { missionService } from "../services/mission";
import type { Coordinate, MissionDraftInput, MissionWaypoint } from "../types/mission";
import type { MissionPlannerValues } from "../components/MissionPlanner";

const empty: Coordinate = { latitude: 0, longitude: 0, altitudeM: 50 };

export function CreateMissionPage({ regionId }: { regionId: string }) {
  const [origin, setOrigin] = useState<Coordinate>({ ...empty });
  const [destination, setDestination] = useState<Coordinate>({ ...empty });
  const [waypoints, setWaypoints] = useState<MissionWaypoint[]>([]);
  const [createdId, setCreatedId] = useState("");
  const [error, setError] = useState("");

  function updateRoute(value: { origin: Coordinate; destination: Coordinate; waypoints: MissionWaypoint[] }) {
    setOrigin(value.origin);
    setDestination(value.destination);
    setWaypoints(value.waypoints);
  }

  async function create(values: MissionPlannerValues) {
    setError("");
    const input: MissionDraftInput = {
      regionId,
      ...values,
      origin,
      destination,
      waypoints
    };
    const result = await missionService.create(input);
    setCreatedId(result.id);
  }

  return <div className="page">
    <h1>Create mission</h1>
    <p className="notice">Creating a draft does not approve the route, reserve airspace, assign a drone, or authorize execution.</p>
    <RouteEditor origin={origin} destination={destination} waypoints={waypoints} onChange={updateRoute} />
    <MissionPlanner onSubmit={create} />
    {error && <p role="alert">{error}</p>}
    {createdId && <p role="status">Mission draft created: {createdId}</p>}
  </div>;
}
