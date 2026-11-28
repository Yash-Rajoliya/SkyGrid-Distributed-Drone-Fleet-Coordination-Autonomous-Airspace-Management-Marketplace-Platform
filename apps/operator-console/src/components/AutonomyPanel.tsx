
import type { AutonomyMode } from "../types/drone";

export function AutonomyPanel(props: {
  mode: AutonomyMode;
  takeoverActive: boolean;
  emergencyActive: boolean;
  onRequestMode: (mode: AutonomyMode) => void;
}) {
  const disabled = props.takeoverActive || props.emergencyActive;
  return <section className="panel">
    <h2>Autonomy mode</h2>
    <p>Current mode: <strong>{props.mode.replaceAll("_", " ")}</strong></p>
    {props.takeoverActive && <p className="notice">Human takeover is active. Autonomy changes are disabled.</p>}
    {props.emergencyActive && <p className="notice">Emergency state is active. Autonomy changes are disabled.</p>}
    <div className="button-row">
      {(["human_controlled", "semi_autonomous", "fully_autonomous"] as AutonomyMode[]).map(mode =>
        <button key={mode} disabled={disabled || mode === props.mode}
          onClick={() => props.onRequestMode(mode)}>
          Request {mode.replaceAll("_", " ")}
        </button>
      )}
    </div>
    <small className="muted">Every request requires server-side authorization and safety validation.</small>
  </section>;
}
