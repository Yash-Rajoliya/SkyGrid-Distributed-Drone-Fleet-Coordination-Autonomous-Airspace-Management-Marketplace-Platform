import { useEffect, useState } from "react";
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
    humanApprovalRequired: props.initial?.humanApprovalRequired ?? true,
  });
  const [busy, setBusy] = useState(false);
  const [validationError, setValidationError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    setValues(prev => ({
      name: props.initial?.name ?? prev.name,
      priority: props.initial?.priority ?? prev.priority,
      autonomyMode: props.initial?.autonomyMode ?? prev.autonomyMode,
      humanApprovalRequired:
        props.initial?.humanApprovalRequired ?? prev.humanApprovalRequired,
    }));
  }, [
    props.initial?.name,
    props.initial?.priority,
    props.initial?.autonomyMode,
    props.initial?.humanApprovalRequired,
  ]);

  function validate(current: MissionPlannerValues): string {
    const trimmed = current.name.trim();
    if (trimmed.length < 3) {
      return "Mission name must be at least 3 characters.";
    }
    if (trimmed.length > 120) {
      return "Mission name must not exceed 120 characters.";
    }
    if (current.autonomyMode === "fully_autonomous" && !current.humanApprovalRequired) {
      return "Fully autonomous mission drafts must retain human approval requirement until authorized.";
    }
    return "";
  }

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (busy) return;

    const err = validate(values);
    if (err) {
      setValidationError(err);
      return;
    }

    setBusy(true);
    setValidationError("");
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

  const isNameValid = values.name.trim().length >= 3 && values.name.trim().length <= 120;

  return (
    <form className="panel" onSubmit={submit}>
      <h2>Mission planner</h2>
      <label>
        Mission name
        <input
          value={values.name}
          minLength={3}
          maxLength={120}
          required
          onChange={e => {
            setValidationError("");
            setValues(v => ({ ...v, name: e.target.value }));
          }}
        />
      </label>
      <label>
        Priority
        <select
          value={values.priority}
          onChange={e =>
            setValues(v => ({ ...v, priority: e.target.value as MissionPriority }))
          }
        >
          <option value="low">Low</option>
          <option value="normal">Normal</option>
          <option value="high">High</option>
          <option value="critical">Critical</option>
        </select>
      </label>
      <label>
        Requested autonomy mode
        <select
          value={values.autonomyMode}
          onChange={e => {
            const nextMode = e.target.value as MissionAutonomyMode;
            setValidationError("");
            setValues(v => ({
              ...v,
              autonomyMode: nextMode,
              humanApprovalRequired:
                nextMode === "fully_autonomous" ? true : v.humanApprovalRequired,
            }));
          }}
        >
          <option value="human_controlled">Human controlled</option>
          <option value="semi_autonomous">Semi-autonomous</option>
          <option value="fully_autonomous">Fully autonomous</option>
        </select>
      </label>
      <label className="check-row">
        <input
          type="checkbox"
          checked={values.humanApprovalRequired}
          onChange={e => {
            setValidationError("");
            setValues(v => ({ ...v, humanApprovalRequired: e.target.checked }));
          }}
        />
        Require human approval
      </label>
      <p className="notice">
        Autonomy mode is a request, not a grant of flight authority.
      </p>
      {validationError && (
        <p role="alert" className="notice">
          {validationError}
        </p>
      )}
      <button type="submit" disabled={busy || !isNameValid}>
        {busy ? "Submitting…" : "Create mission draft"}
      </button>
      {message && <p role="status">{message}</p>}
    </form>
  );
}