
import { useState } from "react";
import type { MissionAutonomyMode, MissionPriority } from "../types/mission";

export interface MissionPlannerValues {
  name: string;
  priority: MissionPriority;
  autonomyMode: MissionAutonomyMode;
  humanApprovalRequired: boolean;
}

export function MissionPlanner(props: {
  initial?: Partial<MissionPlannerValues>;
  onSubmit: (values: MissionPlannerValues) => Promise<void>;
}) {
  const [values, setValues] = useState<MissionPlannerValues>({
    name: props.initial?.name ?? "",
    priority: props.initial?.priority ?? "normal",
    autonomyMode: props.initial?.autonomyMode ?? "human_controlled",
    humanApprovalRequired: props.initial?.humanApprovalRequired ?? true
  });
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (values.name.trim().length < 3 || busy) return;
    setBusy(true);
    setMessage("");
    try {
      await props.onSubmit({ ...values, name: values.name.trim() });
      setMessage("Mission draft submitted.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Unable to submit mission.");
    } finally {
      setBusy(false);
    }
  }

  return <form className="panel" onSubmit={submit}>
    <h2>Mission planner</h2>
    <label>Mission name
      <input value={values.name} minLength={3} maxLength={120} required
        onChange={e => setValues(v => ({ ...v, name: e.target.value }))} />
    </label>
    <label>Priority
      <select value={values.priority} onChange={e => setValues(v => ({ ...v, priority: e.target.value as MissionPriority }))}>
        <option value="low">Low</option><option value="normal">Normal</option>
        <option value="high">High</option><option value="critical">Critical</option>
      </select>
    </label>
    <label>Requested autonomy mode
      <select value={values.autonomyMode}
        onChange={e => setValues(v => ({ ...v, autonomyMode: e.target.value as MissionAutonomyMode }))}>
        <option value="human_controlled">Human controlled</option>
        <option value="semi_autonomous">Semi-autonomous</option>
        <option value="fully_autonomous">Fully autonomous</option>
      </select>
    </label>
    <label className="check-row">
      <input type="checkbox" checked={values.humanApprovalRequired}
        onChange={e => setValues(v => ({ ...v, humanApprovalRequired: e.target.checked }))} />
      Require human approval
    </label>
    <p className="notice">Autonomy mode is a request, not a grant of flight authority.</p>
    <button disabled={busy || values.name.trim().length < 3}>{busy ? "Submitting…" : "Create mission draft"}</button>
    {message && <p role="status">{message}</p>}
  </form>;
}
