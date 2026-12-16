
# Recovery Testing

## Objective

Demonstrate that recovery procedures work under realistic failure conditions and produce auditable evidence.

## Test Types

- Backup restoration tests
- Database point-in-time recovery tests, where configured
- Regional cell rebuilds
- Cross-region recovery exercises
- Kafka consumer and projection reconstruction
- Credential rotation and key recovery
- Network partition and fencing tests
- Corrupted-data detection
- Mission reconciliation tests
- Command-delivery ambiguity tests
- Disaster-recovery tabletop exercises

## Safety Boundaries

Prefer isolated simulators and non-production environments. Production exercises require explicit authorization, bounded scope, rollback criteria, and a safety plan. Never inject uncontrolled failures into live physical operations.

## Test Procedure

1. Define the scenario and success criteria.
2. Record baseline versions, state, and dependencies.
3. Introduce the approved failure.
4. Execute the documented runbook.
5. Measure actual recovery time and data-loss boundary.
6. Validate ownership fencing and safety gates.
7. Check mission and command reconciliation.
8. Verify monitoring, audit evidence, and escalation.
9. Document deviations and corrective actions.
10. Retest material fixes.

## Required Evidence

- Scenario and scope
- Start and completion timestamps
- RTO/RPO measurements against approved objectives
- Backup identifiers and data-integrity results
- Ownership and fencing verification
- Unresolved discrepancies
- Safety and security validation
- Approvals and follow-up actions

## Success Criteria

A successful test restores the intended capability without violating data integrity, authorizing conflicting owners, bypassing safety controls, or duplicating physical effects.

A test that restores infrastructure but leaves mission outcomes ambiguous must report that limitation explicitly.
