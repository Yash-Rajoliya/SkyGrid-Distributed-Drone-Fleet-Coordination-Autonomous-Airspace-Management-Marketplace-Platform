
import { useState } from "react";

export function DroneAssignment(props: {
  assignedDroneIds: string[];
  availableDroneIds: string[];
  onRequestAssignment: (ids: string[]) => Promise<void>;
}) {
  const [selected, setSelected] = useState<string[]>(props.assignedDroneIds);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  function toggle(id: string, checked: boolean) {
    setSelected(current => checked
      ? [...new Set([...current, id])]
      : current.filter(item => item !== id));
  }

  async function submit() {
    if (busy || selected.length === 0) {
      setMessage("Select at least one drone.");
      return;
    }
    setBusy(true);
    setMessage("");
    try {
      await props.onRequestAssignment(selected);
      setMessage("Assignment request submitted. Confirm the resulting assignment from the mission service.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Assignment request failed.");
    } finally { setBusy(false); }
  }

  return <section className="panel">
    <h2>Drone assignment</h2>
    {props.availableDroneIds.length === 0 && <p>No candidate drones loaded.</p>}
    {props.availableDroneIds.map(id => <label className="check-row" key={id}>
      <input type="checkbox" checked={selected.includes(id)}
        onChange={e => toggle(id, e.target.checked)} />{id}
    </label>)}
    <button disabled={busy || selected.length === 0} onClick={submit}>
      {busy ? "Submitting…" : "Request assignment"}
    </button>
    <p className="muted">Eligibility, battery reserve, payload, regional ownership, fencing and safety checks must be repeated by the backend.</p>
    {message && <p role="status">{message}</p>}
  </section>;
}
