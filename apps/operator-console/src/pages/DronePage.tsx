
import { useState } from "react";
import { useFleet } from "../hooks/useFleet";
import { HumanTakeoverPanel } from "../components/HumanTakeoverPanel";
import { autonomyService } from "../services/autonomy";

export function DronePage({ regionId }: { regionId: string }) {
  const { drones, error } = useFleet(regionId);
  const [selected, setSelected] = useState("");
  const drone = drones.find(d => d.id === selected);

  async function takeover(reason: string) {
    if (!drone) throw new Error("Select a drone first.");
    await autonomyService.requestHumanTakeover(regionId, drone.id, reason);
  }

  return <div className="page"><h1>Drone details</h1>
    {error && <p role="alert" className="notice">{error}</p>}
    <label>Select drone
      <select value={selected} onChange={e => setSelected(e.target.value)}>
        <option value="">Choose a drone</option>
        {drones.map(d => <option key={d.id} value={d.id}>{d.name} ({d.id})</option>)}
      </select>
    </label>
    {drone && <><section className="panel"><h2>{drone.name}</h2>
      <p>Status: {drone.status} · Health: {drone.health}</p>
      <p>Battery: {drone.batteryPercent}% · Region: {drone.regionId}</p>
      <p>Last seen: {drone.lastSeenAt ?? "Unknown"}</p>
      <p>Emergency: {drone.emergencyActive ? "Active" : "Not reported"}</p>
    </section><HumanTakeoverPanel droneId={drone.id} active={drone.takeoverActive}
      emergencyActive={drone.emergencyActive} onRequest={takeover} /></>}
  </div>;
}
