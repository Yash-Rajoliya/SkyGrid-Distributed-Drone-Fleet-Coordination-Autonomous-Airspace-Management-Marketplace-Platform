# Incident Severity

## 1. Purpose

Provide a consistent framework for classifying incidents and allocating response urgency.

## 2. Severity Dimensions

Consider:

- Risk to people, aircraft or the operating environment.
- Impact on active missions and command correctness.
- Geographic and fleet scope.
- Loss or corruption of authoritative state.
- Availability of required safety controls.
- Data security or regulatory exposure.
- Duration, recoverability and uncertainty.

## 3. Example Severity Levels

| Level | Illustrative criteria | Response approach |
|---|---|---|
| SEV-1 — Critical | Credible immediate safety risk, broad command-integrity failure or critical control unavailable | Immediate incident command and safety escalation |
| SEV-2 — High | Significant regional or mission impact, major degradation or substantial recovery risk | Urgent coordinated response |
| SEV-3 — Moderate | Limited service impact with a viable workaround and no identified immediate safety emergency | Service-owner-led response with tracking |
| SEV-4 — Low | Minor issue, noncritical degradation or documentation/maintenance defect | Normal prioritization and scheduled remediation |

These examples must be calibrated to the organization's approved incident policy and applicable regulatory obligations.

## 4. Severity Versus Priority

Severity reflects impact and risk. Priority determines ordering against other work. A lower-volume safety-related incident may be more severe than a high-volume analytics outage.

## 5. Unknown Impact

If command outcome, telemetry freshness or safety status cannot be established, classify the uncertainty explicitly. Do not downgrade severity solely because evidence is missing.

## 6. Reclassification

Severity may change as evidence improves. Record the reason, timestamp and approving incident role.

## 7. Reporting

Dashboards and incident communications should show current severity, affected scope, known impact, unknowns, owner and next action.