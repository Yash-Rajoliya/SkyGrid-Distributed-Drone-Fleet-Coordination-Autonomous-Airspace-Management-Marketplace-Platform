
---
name: Safety issue
about: Report a potential safety hazard or unsafe system behavior
title: "[SAFETY] "
labels: ["safety", "priority-review"]
assignees: []
---

## Safety concern
Describe the potential hazard or unsafe behavior clearly.

## Immediate operational impact
- [ ] No known operational impact; design concern only
- [ ] Simulation-only impact
- [ ] Staging or test environment impact
- [ ] Potential live operational impact
- [ ] Confirmed live operational impact
- [ ] Unknown

Do not include sensitive flight details, personal information, or credentials.

## Affected subsystem
- [ ] Command authorization
- [ ] Deterministic safety validation
- [ ] Airspace / geofence / separation
- [ ] Mission orchestration
- [ ] Autonomy / planning
- [ ] Telemetry freshness or integrity
- [ ] Emergency preemption
- [ ] Human takeover
- [ ] Regional failover
- [ ] Other:

## Trigger and conditions
Describe the triggering conditions, system state, and relevant timing.

## Expected safe behavior
What should the system do to prevent or mitigate harm?

## Observed or suspected behavior
Include sanitized evidence and distinguish confirmed facts from hypotheses.

## Failure handling
- What happens if the safety engine is unavailable?
- Are stale commands or state updates rejected?
- Can autonomous execution continue without valid authorization?
- Is there a documented manual-control or emergency procedure?

## Reproduction
Provide a minimal simulator scenario or regression test where possible. Do not reproduce the issue against a live fleet.

## Mitigation
Describe any known safe containment measure. Do not recommend bypassing safety controls.

## Required follow-up
- [ ] Safety-engine regression test
- [ ] Mission / autonomy integration test
- [ ] Simulation or replay
- [ ] Threat or hazard analysis
- [ ] Architecture review
- [ ] Runbook update

## Related artifacts
Link sanitized logs, issue references, scenario files, and design documents.
