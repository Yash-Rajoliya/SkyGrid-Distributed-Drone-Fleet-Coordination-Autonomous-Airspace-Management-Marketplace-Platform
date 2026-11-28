import { useEffect, useMemo, useState } from "react";
import type { CandidateDrone } from "../types/mission";

const UNAVAILABLE_STATUSES = new Set([
  "unavailable",
  "offline",
  "disconnected",
  "maintenance",
  "in_flight",
  "emergency",
]);

function normalizeCandidates(
  availableDrones: CandidateDrone[] | undefined,
  availableDroneIds: string[],
  assignedDroneIds: string[],
): CandidateDrone[] {
  const map = new Map<string, CandidateDrone>();

  if (availableDrones && availableDrones.length > 0) {
    for (const d of availableDrones) {
      if (d.id?.trim()) {
        map.set(d.id.trim(), {
          id: d.id.trim(),
          name: d.name,
          status: d.status || "available",
        });
      }
    }
  } else {
    for (const id of availableDroneIds) {
      const trimmed = id.trim();
      if (trimmed && !map.has(trimmed)) {
        map.set(trimmed, { id: trimmed, status: "available" });
      }
    }
  }

  for (const id of assignedDroneIds) {
    const trimmed = id.trim();
    if (trimmed && !map.has(trimmed)) {
      map.set(trimmed, { id: trimmed, status: "available" });
    }
  }

  return Array.from(map.values());
}

export function DroneAssignment(props: {
  assignedDroneIds: string[];
  availableDroneIds: string[];
  availableDrones?: CandidateDrone[];
  disabled?: boolean;
  onRequestAssignment: (ids: string[]) => Promise<void>;
}) {
  const candidates = useMemo(
    () =>
      normalizeCandidates(
        props.availableDrones,
        props.availableDroneIds,
        props.assignedDroneIds,
      ),
    [props.availableDrones, props.availableDroneIds, props.assignedDroneIds],
  );

  const selectableIds = useMemo(
    () =>
      new Set(
        candidates
          .filter(d => !UNAVAILABLE_STATUSES.has(d.status.toLowerCase()))
          .map(d => d.id),
      ),
    [candidates],
  );

  const [selected, setSelected] = useState<string[]>(() =>
    props.assignedDroneIds.filter(id => selectableIds.has(id)),
  );
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  useEffect(() => {
    setSelected(props.assignedDroneIds.filter(id => selectableIds.has(id)));
  }, [props.assignedDroneIds, selectableIds]);

  function toggle(id: string, checked: boolean) {
    if (!selectableIds.has(id)) return;
    setMessage("");
    setSelected(current =>
      checked ? [...new Set([...current, id])] : current.filter(item => item !== id),
    );
  }

  async function submit() {
    if (busy || props.disabled) return;
    const validIds = selected.filter(id => selectableIds.has(id));
    if (validIds.length === 0) {
      setMessage("Select at least one available drone.");
      return;
    }

    setBusy(true);
    setMessage("");
    try {
      await props.onRequestAssignment(validIds);
      setMessage(
        "Assignment request submitted. Confirm the resulting assignment from the mission service.",
      );
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Assignment request failed.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="panel">
      <h2>Drone assignment</h2>
      {candidates.length === 0 && <p>No candidate drones loaded.</p>}
      {candidates.map(drone => {
        const isUnavailable = UNAVAILABLE_STATUSES.has(drone.status.toLowerCase());
        return (
          <label className="check-row" key={drone.id}>
            <input
              type="checkbox"
              disabled={busy || props.disabled || isUnavailable}
              checked={selected.includes(drone.id)}
              onChange={e => toggle(drone.id, e.target.checked)}
            />
            <span>
              {drone.name || drone.id}{" "}
              <small className="muted">({drone.status})</small>
            </span>
          </label>
        );
      })}
      <button
        type="button"
        disabled={busy || props.disabled || selected.length === 0}
        onClick={submit}
      >
        {busy ? "Submitting…" : "Request assignment"}
      </button>
      <p className="muted">
        Eligibility, battery reserve, payload, regional ownership, fencing and safety
        checks must be repeated by the backend.
      </p>
      {message && <p role="status">{message}</p>}
    </section>
  );
}