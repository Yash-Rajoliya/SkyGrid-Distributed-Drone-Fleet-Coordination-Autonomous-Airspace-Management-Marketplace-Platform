# Safety Metrics

## 1. Purpose

Safety metrics make safety-control behavior, uncertainty, operational exposure, and remediation visible to engineers and authorized safety personnel.

Metrics support oversight; they do not independently certify that operations are safe.

## 2. Metric categories

### Safety-gate outcomes
- Evaluations by gate and outcome.
- Rejections by stable reason category.
- Indeterminate evaluations.
- Stale or missing required evidence.
- Attempts blocked by policy or authorization.

### Conflict management
- Predicted conflicts by classification and severity.
- Time to detection and resolution.
- Mitigation proposals rejected by deterministic validation.
- Unresolved conflicts and repeated conflicts.

### Command integrity
- Rejected stale fencing epochs.
- Duplicate command suppression.
- Expired-command rejection.
- Signature or authorization failures.
- Commands awaiting acknowledgment or outcome reconciliation.

### Operational state quality
- Telemetry freshness violations.
- Position uncertainty and sequence gaps.
- Battery or weather evidence unavailable when required.
- Missions in paused, recovery-required, or indeterminate states.

### Human intervention
- Takeover requests and confirmed takeovers.
- Approval latency and expiry.
- Failed or incomplete handover attempts.
- Escalations requiring qualified intervention.

## 3. Interpretation

An increase in safety-gate rejections can indicate a real operational issue, improved detection, a policy change, or an instrumentation change. Investigate the cause instead of treating every increase as system degradation.

Likewise, a low rejection count does not prove safety; it may indicate missing instrumentation or bypassed controls.

## 4. Data protection

Restrict detailed safety-event access according to operational responsibilities. Preserve required audit evidence under approved retention and privacy rules.

## 5. Acceptance criteria

Safety dashboards expose rejected and indeterminate outcomes, stale evidence, and unresolved command states. No metric target incentivizes suppressing valid safety checks or avoiding required escalation.
