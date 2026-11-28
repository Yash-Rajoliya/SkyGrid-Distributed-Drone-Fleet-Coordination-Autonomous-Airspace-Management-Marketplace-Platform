import { useEffect, useRef, useState } from "react";

export function EmergencyControls(props: {
  droneId: string;
  active: boolean;
  onRequest: (reason: string) => Promise<void>;
}) {
  const [reason, setReason] = useState("");
  const [confirmChecked, setConfirmChecked] = useState(false);
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState("");
  const inFlightRef = useRef(false);

  useEffect(() => {
    setResult("");
    setConfirmChecked(false);
    setBusy(false);
    inFlightRef.current = false;
  }, [props.droneId]);

  async function submit() {
    if (
      inFlightRef.current ||
      !props.droneId ||
      reason.trim().length < 8 ||
      !confirmChecked ||
      busy
    ) {
      return;
    }

    const confirmed = window.confirm(
      `Confirm emergency-action request for drone "${props.droneId}"?\nReason: "${reason.trim()}"\nThis UI does not directly trigger a hardware emergency stop.`,
    );
    if (!confirmed) return;

    inFlightRef.current = true;
    setBusy(true);
    setResult("");
    try {
      await props.onRequest(reason.trim());
      setResult(
        "Emergency request acknowledged. This does not confirm execution or aircraft state.",
      );
      setReason("");
      setConfirmChecked(false);
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Emergency request failed.");
    } finally {
      inFlightRef.current = false;
      setBusy(false);
    }
  }

  return (
    <section className="panel">
      <h2>Emergency controls</h2>
      <p className="notice">
        Use the designated emergency procedure. A browser request is not a replacement
        for onboard failsafes or approved emergency controls.
      </p>
      <p>
        Reported emergency state:{" "}
        <strong>{props.active ? "Active" : "Not confirmed active"}</strong>
      </p>
      <label>
        Reason
        <textarea
          rows={3}
          value={reason}
          disabled={busy}
          onChange={e => setReason(e.target.value)}
          placeholder="Describe the emergency or hazard"
        />
      </label>
      <label className="checkbox-row">
        <input
          type="checkbox"
          checked={confirmChecked}
          disabled={busy}
          onChange={e => setConfirmChecked(e.target.checked)}
        />
        <span>I have verified the hazard and approved emergency procedure</span>
      </label>
      <button
        className="danger"
        disabled={
          busy || !props.droneId || reason.trim().length < 8 || !confirmChecked
        }
        onClick={submit}
      >
        {busy ? "Submitting…" : "Submit emergency request"}
      </button>
      {result && <p role="status">{result}</p>}
    </section>
  );
}