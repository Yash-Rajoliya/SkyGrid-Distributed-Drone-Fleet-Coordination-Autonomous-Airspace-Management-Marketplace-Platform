
import { SafetyPanel } from "../components/SafetyPanel";

export function SafetyPage() {
  return <div className="page"><h1>Safety</h1>
    <SafetyPanel checks={[]} />
    <section className="panel"><h2>Safety enforcement path</h2>
      <ol>
        <li>Autonomous decision proposes an action.</li>
        <li>Policy evaluation and deterministic safety validation.</li>
        <li>Authorization and command signing.</li>
        <li>Regional command service rechecks expiry, sequence, ownership and fencing.</li>
        <li>Telemetry and outcome verification update mission state.</li>
      </ol>
      <p className="notice">No flight-safety conclusion is inferred from missing UI data.</p>
    </section>
  </div>;
}

import { SafetyPanel } from "../components/SafetyPanel";

export function SafetyPage() {
  return <div className="page"><h1>Safety</h1>
    <SafetyPanel checks={[]} />
    <section className="panel"><h2>Safety enforcement path</h2>
      <ol>
        <li>Autonomous decision proposes an action.</li>
        <li>Policy evaluation and deterministic safety validation.</li>
        <li>Authorization and command signing.</li>
        <li>Regional command service rechecks expiry, sequence, ownership and fencing.</li>
        <li>Telemetry and outcome verification update mission state.</li>
      </ol>
      <p className="notice">No flight-safety conclusion is inferred from missing UI data.</p>
    </section>
  </div>;
}
