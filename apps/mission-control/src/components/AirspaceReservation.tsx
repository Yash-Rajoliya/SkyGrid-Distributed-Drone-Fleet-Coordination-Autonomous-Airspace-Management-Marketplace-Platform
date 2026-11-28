
import { useState } from "react";

export function AirspaceReservation(props: {
  status: "not_requested" | "pending" | "reserved" | "rejected";
  onRequest: () => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  async function request() {
    if (busy || props.status === "reserved") return;
    setBusy(true);
    setMessage("");
    try {
      await props.onRequest();
      setMessage("Reservation request submitted. The displayed status changes only after authoritative confirmation.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Reservation request failed.");
    } finally { setBusy(false); }
  }

  return <section className="panel">
    <h2>Airspace reservation</h2>
    <p>Current status: <strong>{props.status.replaceAll("_", " ")}</strong></p>
    <button disabled={busy || props.status === "reserved" || props.status === "pending"}
      onClick={request}>{busy ? "Submitting…" : "Request reservation"}</button>
    <p className="muted">Reservation requests require conflict checks, time-window validation and the authoritative airspace service's approval.</p>
    {message && <p role="status">{message}</p>}
  </section>;
}
