
import { useState } from "react";
import type { MissionAutonomyMode } from "../types/mission";

export function AutonomyConfiguration(props: {
  mode: MissionAutonomyMode;
  humanApprovalRequired: boolean;
  takeoverActive: boolean;
  emergencyActive: boolean;
  onSubmit: (mode: MissionAutonomyMode, humanApprovalRequired: boolean) => Promise<void>;
}) {
  const [mode, setMode] = useState(props.mode);
  const [approval, setApproval] = useState(props.humanApprovalRequired);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  async function submit() {
    if (busy || props.takeoverActive || props.emergencyActive) return;
    setBusy(true);
    setMessage("");
    try {
      await props.onSubmit(mode, approval);
      setMessage("Configuration request submitted. Current execution policy remains authoritative until confirmed.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Configuration request failed.");
    } finally { setBusy(false); }
  }

  const blocked = busy || props.takeoverActive || props.emergencyActive;

  return <section className="panel">
    <h2>Autonomy configuration</h2>
    {props.takeoverActive && <p className="notice">Human takeover active. Autonomy changes are disabled.</p>}
    {props.emergencyActive && <p className="notice">Emergency active. Autonomy changes are disabled.</p>}
    <label>Requested mode<select value={mode} disabled={blocked}
      onChange={e => setMode(e.target.value as MissionAutonomyMode)}>
      <option value="human_controlled">Human controlled</option>
      <option value="semi_autonomous">Semi-autonomous</option>
      <option value="fully_autonomous">Fully autonomous</option>
    </select></label>
    <label className="check-row"><input type="checkbox" checked={approval} disabled={blocked}
      onChange={e => setApproval(e.target.checked)} />Require human approval</label>
    <p className="notice">Fully autonomous operation still requires bounded policies, deterministic safety gates and emergency preemption.</p>
    <button disabled={blocked} onClick={submit}>Submit configuration request</button>
    {message && <p role="status">{message}</p>}
  </section>;
}
