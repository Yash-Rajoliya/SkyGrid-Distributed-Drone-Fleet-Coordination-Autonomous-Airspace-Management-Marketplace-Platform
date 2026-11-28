
import { useState } from "react";
import { useFleet } from "../hooks/useFleet";
import { AutonomyPanel } from "../components/AutonomyPanel";
import { autonomyService } from "../services/autonomy";
import type { AutonomyMode } from "../types/drone";

export function AutonomyPage({ regionId }: { regionId: string }) {
  const { drones, error } = useFleet(regionId);
  const [droneId, setDroneId] = useState("");
  const [message, setMessage] = useState("");
  const drone = drones.find(d => d.id === droneId);

  async function requestMode(mode: AutonomyMode) {
    if (!drone) return;
    const reason = window.prompt("Reason for autonomy-mode request:");
    if (!reason?.trim()) return;
    try {
      const result = await autonomyService.requestModeChange(regionId, drone.id, mode, reason.trim());
      setMessage(`Request ${result.requestId}: ${result.status}. Current mode remains unchanged until confirmed by the service.`);
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Mode request failed.");
    }
  }

  return <div className="page"><h1>Autonomy management</h1>
    {error && <p role="alert" className="notice">{error}</p>}
    <label>Drone<select value={droneId} onChange={e => setDroneId(e.target.value)}>
      <option value="">Choose drone</option>{drones.map(d => <option key={d.id} value={d.id}>{d.name}</option>)}
    </select></label>
    {drone && <AutonomyPanel mode={drone.autonomyMode}
      takeoverActive={drone.takeoverActive} emergencyActive={drone.emergencyActive}
      onRequest={requestMode} />}
    {message && <p role="status">{message}</p>}
  </div>;
}
