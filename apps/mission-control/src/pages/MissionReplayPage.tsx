
import { useState } from "react";
import { missionService } from "../services/mission";
import type { MissionEvent } from "../types/mission";
import { MissionTimeline } from "../components/MissionTimeline";

export function MissionReplayPage(props: {
  regionId: string;
  missionId: string;
}) {
  const [from, setFrom] = useState(() => new Date(Date.now() - 60 * 60 * 1000).toISOString());
  const [to, setTo] = useState(() => new Date().toISOString());
  const [events, setEvents] = useState<MissionEvent[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function load() {
    if (Date.parse(from) >= Date.parse(to)) {
      setError("Start time must precede end time.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      const result = await missionService.replay(props.regionId, props.missionId, from, to);
      setEvents(result);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Replay data unavailable.");
    } finally {
      setBusy(false);
    }
  }

  return <div className="page">
    <h1>Mission replay</h1>
    <p>Mission: {props.missionId}</p>
    <section className="panel">
      <label>From (ISO timestamp)<input value={from} onChange={e => setFrom(e.target.value)} /></label>
      <label>To (ISO timestamp)<input value={to} onChange={e => setTo(e.target.value)} /></label>
      <button disabled={busy} onClick={load}>{busy ? "Loading…" : "Load replay events"}</button>
      {error && <p role="alert">{error}</p>}
    </section>
    <MissionTimeline events={events} />
    <p className="muted">This event timeline is not a deterministic flight simulation. Replay fidelity depends on retained telemetry, commands, policy versions and recorded system state.</p>
  </div>;
}
