
import { useState } from "react";

export function TakeoverControl(props: {
  droneId: string;
  active: boolean;
  disabled: boolean;
  onRequest: (reason: string) => Promise<void>;
}) {
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState("");

  async function submit() {
    if (reason.trim().length < 8 || busy || props.disabled) return;
    setBusy(true);
    setResult("");
    try {
      await props.onRequest(reason.trim());
      setResult("Takeover request submitted. Confirm activation from authoritative telemetry.");
      setReason("");
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Takeover request failed.");
    } finally {
      setBusy(false);
    }
  }

  return <section className="panel">
    <h2>Human takeover</h2>
    <p>Drone: {props.droneId}</p>
    <p>Reported state: <strong>{props.active ? "Active" : "Not confirmed active"}</strong></p>
    <label>Reason<textarea rows={3} value={reason} onChange={e => setReason(e.target.value)}
      placeholder="Explain why human control is required" /></label>
    <button disabled={props.disabled || props.active || busy || reason.trim().length < 8}
      onClick={submit}>{busy ? "Submitting…" : "Request takeover"}</button>
    {result && <p role="status">{result}</p>}
  </section>;
}
