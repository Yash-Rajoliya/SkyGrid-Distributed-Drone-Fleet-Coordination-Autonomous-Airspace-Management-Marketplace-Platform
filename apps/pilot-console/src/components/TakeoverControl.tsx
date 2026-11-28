import { useEffect, useRef, useState } from "react";

export function TakeoverControl(props: {
  droneId: string;
  active: boolean;
  disabled: boolean;
  onRequest: (reason: string) => Promise<void>;
}) {
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState("");
  const inFlightRef = useRef(false);

  useEffect(() => {
    setResult("");
    setBusy(false);
    inFlightRef.current = false;
  }, [props.droneId, props.active]);

  async function submit() {
    if (
      inFlightRef.current ||
      reason.trim().length < 8 ||
      busy ||
      props.disabled ||
      props.active ||
      !props.droneId
    ) {
      return;
    }

    inFlightRef.current = true;
    setBusy(true);
    setResult("");
    try {
      await props.onRequest(reason.trim());
      setResult(
        "Takeover request acknowledged. Confirm activation from authoritative telemetry.",
      );
      setReason("");
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Takeover request failed.");
    } finally {
      inFlightRef.current = false;
      setBusy(false);
    }
  }

  return (
    <section className="panel">
      <h2>Human takeover</h2>
      <p>Drone: {props.droneId || "None selected"}</p>
      <p>
        Authoritative state:{" "}
        <strong>{props.active ? "Active" : "Not confirmed active"}</strong>
      </p>
      <label>
        Reason
        <textarea
          rows={3}
          value={reason}
          disabled={props.active || busy}
          onChange={e => setReason(e.target.value)}
          placeholder="Explain why human control is required"
        />
      </label>
      <button
        disabled={
          !props.droneId ||
          props.disabled ||
          props.active ||
          busy ||
          reason.trim().length < 8
        }
        onClick={submit}
      >
        {busy ? "Submitting…" : props.active ? "Takeover active" : "Request takeover"}
      </button>
      {result && <p role="status">{result}</p>}
    </section>
  );
}