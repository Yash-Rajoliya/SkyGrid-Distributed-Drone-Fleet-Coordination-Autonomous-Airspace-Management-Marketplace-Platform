# Alerting Strategy

## 1. Purpose

Alerting turns operational signals into actionable notifications that help the responsible team prevent or reduce impact.

Alerts should identify a condition requiring investigation or action, not merely report every unusual measurement.

## 2. Alert classes

- **Critical:** immediate risk to a mandatory control, command integrity, or active operational safety.
- **High:** significant regional degradation, persistent workflow failures, or material recovery blockage.
- **Warning:** approaching capacity limits, rising error-budget consumption, or elevated backlog.
- **Informational:** nonurgent events suitable for dashboards or periodic review.

Severity definitions and response times must be approved by operational policy.

## 3. Alert design

Each alert should specify:
- Stable name and severity.
- Trigger condition and evaluation window.
- Service, region, and affected capability.
- Impact and supporting evidence.
- Runbook and escalation route.
- Deduplication key and grouping behavior.
- Recovery or resolution condition.
- Owner and review date.

## 4. Alert signals

Prioritize user-visible symptoms, SLO burn rates, queue age, critical dependency failure, stale safety evidence, invalid ownership, command reconciliation backlog, and regional recovery status.

Use symptom-based alerts alongside cause-oriented alerts. A high CPU alert is useful context, but an SLO-impact alert may better identify actual user harm.

## 5. Noise control

Use grouping, deduplication, inhibition, maintenance windows, and escalation policies. Do not suppress independent safety-critical alerts simply because a broader infrastructure incident is active.

## 6. Missing telemetry

Alert when essential monitoring data disappears or becomes stale. Absence of an alert is not proof of health if the alerting pipeline itself is impaired.

## 7. Acceptance criteria

Critical alerts have owners and runbooks. Alert routing is tested, paging noise is reviewed, and the monitoring pipeline has its own health signals.
