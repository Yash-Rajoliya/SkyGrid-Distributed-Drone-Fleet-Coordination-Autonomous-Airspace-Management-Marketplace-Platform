# Supervised Autonomy Mode

## 1. Purpose

Supervised autonomy permits the platform to perform a broader, preapproved set of mission actions while an authorized human supervises operation and can intervene under defined conditions.

Supervision requirements must be explicit. The label alone does not establish whether continuous visual observation, periodic review, or another supervision mechanism is required.

## 2. Policy Definition

Each approved configuration specifies:
- Eligible mission and drone types.
- Permitted autonomous actions.
- Geographic and operational boundaries.
- Required supervisory role and availability.
- Monitoring and communication requirements.
- Escalation conditions.
- Takeover and emergency behavior.
- Conditions for suspending autonomy.

## 3. Runtime Operation

The autonomy system proposes or executes actions within its approved authority. Independent policy and safety enforcement remains active for every applicable command.

The supervisory interface exposes mission progress, significant decisions, alerts, communication status, and the information needed to intervene.

## 4. Intervention Triggers

Examples include a safety-rule violation, unexpected environment, uncertain command outcome, degraded drone, stale critical telemetry, communication failure, or an explicit operator request.

## 5. Supervisor Unavailability

If required supervision is lost, the platform follows the configured policy for pausing, holding, returning, landing, or another approved response. The appropriate action depends on vehicle capability, environment, and applicable operating rules; it must not be assumed universally.

## 6. Return to Autonomy

Resumption requires verifying supervisor availability where required, mission ownership, current constraints, vehicle health, command state, and the conditions specified by the mode-transition policy.

## 7. Audit and Observability

Record autonomy decisions, supervisory alerts, response times, takeover events, policy version, and unresolved safety conditions.

## 8. Acceptance Criteria

- The supervision contract is machine-readable and versioned.
- Loss of required supervision triggers the configured response.
- Autonomous actions remain inside the approved operational envelope.
- Resumption requires explicit validation.