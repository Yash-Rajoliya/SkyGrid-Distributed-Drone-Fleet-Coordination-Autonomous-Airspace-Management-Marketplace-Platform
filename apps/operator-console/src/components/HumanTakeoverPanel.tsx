import { useEffect, useState } from "react";

export function HumanTakeoverPanel(props: {
  droneId: string;
  active: boolean;
  emergencyActive: boolean;
  onRequest: (reason: string) => Promise<void>;
}) {
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  useEffect(() => {
    setMessage("");
  }, [props.droneId]);

  async function submit() {
    if (reason.trim().length < 8 || busy || props.emergencyActive || !props.droneId) return;
    setBusy(true);
    setMessage("");
    try {
      await props.onRequest(reason.trim());
      setMessage("Takeover request submitted. Confirm actual state from the authoritative service.");
      setReason("");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Request failed.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="panel">
      <h2>Human takeover</h2>
      <p>Drone: {props.droneId || "None selected"}</p>
      <p>
        Authoritative state: <strong>{props.active ? "Active" : "Not active / unconfirmed"}</strong>
      </p>
      {props.emergencyActive && (
        <p className="notice">Emergency active. Use the designated emergency procedure.</p>
      )}
      <label>
        Reason
        <textarea
          value={reason}
          onChange={e => setReason(e.target.value)}
          placeholder="Describe the operational reason"
          rows={3}
        />
      </label>
      <button
        className="danger"
        disabled={!props.droneId || busy || props.emergencyActive || reason.trim().length < 8}
        onClick={submit}
      >
        {busy ? "Submitting…" : "Request human takeover"}
      </button>
      {message && <p role="status">{message}</p>}
    </section>
  );
}