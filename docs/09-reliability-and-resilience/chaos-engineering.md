# Chaos Engineering

## 1. Purpose

Chaos engineering evaluates resilience under realistic, controlled disturbances and tests whether the platform's reliability assumptions hold in practice.

It extends fault injection through hypothesis-driven experiments, measurable steady state, and continuous learning.

## 2. Steady-state hypotheses

Examples include:
- Authoritative mutations never succeed under an invalid fencing epoch.
- A model-serving outage does not bypass deterministic safety controls.
- A broker outage produces bounded backlog and visible degradation.
- Duplicate event delivery does not create duplicate durable assignments.
- A lost command acknowledgment results in reconciliation rather than blind replay.
- A regional partition cannot create two valid owners for the same authoritative shard.

## 3. Experiment maturity

1. Unit-level failure tests.
2. Service integration tests.
3. Isolated multi-service staging experiments.
4. Regional recovery and partition simulations.
5. Carefully approved production experiments limited to low-risk, reversible behavior.

Do not jump directly to production experiments before the system's basic safety and recovery tests are reliable.

## 4. Guardrails

- Obtain appropriate approval and declare the experiment window.
- Limit the blast radius and use explicit target selection.
- Define automatic abort thresholds.
- Ensure operators can stop the experiment.
- Avoid testing against live physical operations unless specifically authorized and safety-controlled.
- Preserve logs, traces, configuration, and recovery evidence.

## 5. Learning loop

Document the hypothesis, experiment, observed behavior, deviations, root cause, remediation owner, due date, and retest result. Repeat the experiment after remediation.

## 6. Acceptance criteria

Chaos experiments are controlled, auditable, and aligned with service objectives. No experiment is considered successful merely because the injected fault occurred; the expected safe behavior and recovery must also be demonstrated.
