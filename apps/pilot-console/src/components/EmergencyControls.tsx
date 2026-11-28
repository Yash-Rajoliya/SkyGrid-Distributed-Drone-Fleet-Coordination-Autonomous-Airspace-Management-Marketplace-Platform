
import { useState } from "react";

export function EmergencyControls(props: {
  droneId: string;
  active: boolean;
  onRequest: (reason: string) => Promise<void>;
}) {
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState("");

  async function submit() {
    if (!props.droneId || reason.trim().length < 8 || busy) return;
    const confirmed = window.confirm(
      "Submit an emergency-action request to the authorized service? This UI does not directly trigger a hardware emergency stop."
    );
    if (!confirmed) return;

    setBusy(true);
    setResult("");
    try {
      await props.onRequest(reason.trim());
      setResult("Emergency request submitted. This does not confirm execution or aircraft state.");
      setReason("");
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Emergency request failed.");
    } finally {
      setBusy(false);
    }
  }

  return <section className="panel">
    <h2>Emergency controls</h2>
    <p className="notice">Use the designated emergency procedure. A browser request is not a replacement for onboard failsafes or approved emergency controls.</p>
    <p>Reported emergency state: <strong>{props.active ? "Active" : "Not confirmed active"}</strong></p>
    <label>Reason<textarea rows={3} value={reason} onChange={e => setReason(e.target.value)}
      placeholder="Describe the emergency or hazard" /></label>
    <button className="danger" disabled={busy || !props.droneId || reason.trim().length < 8}
      onClick={submit}>{busy ? "Submitting…" : "Submit emergency request"}</button>
    {result && <p role="status">{result}</p>}
  </section>;
}
