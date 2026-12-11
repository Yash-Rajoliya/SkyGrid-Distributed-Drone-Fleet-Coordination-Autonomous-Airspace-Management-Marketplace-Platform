
# Use Cases

## 1. Purpose

This document defines representative user and system workflows that the platform is expected to support. Each use case identifies its actors, preconditions, primary flow, alternate outcomes, and important safeguards.

The scenarios describe intended behavior. They are not evidence that an implementation or external integration already exists.

## 2. UC-01 — Register a Drone

**Primary actor:** Fleet Operator  
**Supporting components:** Identity, Fleet, Audit

**Preconditions**
- The operator is authenticated and authorized for the target fleet or tenant.
- Required registration data is available.
- The drone identity can be validated under the applicable registration policy.

**Primary flow**
1. The operator submits registration details.
2. The Fleet service validates required fields and identity constraints.
3. The service creates the drone record using an idempotent operation.
4. The registration result and initial lifecycle state are persisted.
5. A domain event is published through the approved reliable-publication mechanism.
6. The operator receives the resulting drone identifier and status.

**Alternate outcomes**
- Invalid or conflicting identity: reject and provide a safe error.
- Duplicate request: return the existing result where the idempotency contract permits.
- Persistence or publication failure: preserve durable state and publication recovery behavior.

## 3. UC-02 — Validate Pilot Eligibility

**Primary actor:** Dispatcher  
**Supporting components:** Pilot, Identity, Mission

1. The dispatcher requests eligibility for a pilot and proposed operation.
2. The system verifies identity, certification scope, validity period, revocation status, and relevant availability.
3. The result includes the applicable decision and relevant freshness metadata.
4. The assignment workflow revalidates eligibility when required by the operation's policy.

An earlier eligibility result must not be treated as permanently valid if certification or assignment conditions change.

## 4. UC-03 — Reserve Airspace

**Primary actor:** Dispatcher or authorized marketplace workflow  
**Supporting components:** Airspace, Conflict, Mission

1. The requester submits the intended spatial region, altitude conventions, and time interval.
2. The Airspace service validates the request against current restrictions and capacity.
3. Conflict checks evaluate relevant existing reservations.
4. The service atomically or equivalently safely commits the reservation under its ownership boundary.
5. The requester receives a confirmed, rejected, or pending result.
6. The reservation lifecycle is published and audited.

Concurrent requests must not silently exceed the capacity rules. Reservation confirmation is not, by itself, a complete flight authorization.

## 5. UC-04 — Create and Assign a Mission

**Primary actor:** Dispatcher or authorized client  
**Supporting components:** Mission, Fleet, Pilot, Airspace, Planning, Safety

1. The requester creates a mission with goals and constraints.
2. The Mission Orchestrator persists the initial state.
3. Required resources, pilot eligibility, airspace conditions, and mission prerequisites are evaluated.
4. Candidate assignments and plans are produced.
5. Required constraints and conflicts are checked.
6. The assignment is committed under mission ownership and concurrency controls.
7. The mission becomes ready for the next permitted stage.

If prerequisites are missing, the mission remains in an appropriate non-executable state. A partial workflow must be recoverable and auditable.

## 6. UC-05 — Plan and Validate a Route

**Primary actor:** Mission Orchestrator  
**Supporting components:** Planning, Airspace, Conflict, Safety

1. The planning component receives mission constraints and relevant state snapshots.
2. It generates one or more candidate routes.
3. Each candidate is evaluated against spatial, temporal, capability, and policy constraints.
4. Conflict checks identify incompatible reservations or operations.
5. Applicable safety validation evaluates the proposed plan.
6. A permitted route version is recorded for subsequent workflow use.

If source data is stale, a dependency fails, or a candidate cannot be validated, the route must not be treated as approved.

## 7. UC-06 — Execute a Command

**Primary actor:** Authorized mission or control workflow  
**Supporting components:** Identity, Mission, Safety, Command, Drone Connectivity

1. A command request is associated with an authorized mission and current operating context.
2. The command service verifies caller authority, mission ownership, sequence, and expiry.
3. Applicable safety and policy gates evaluate the action.
4. The command is signed or otherwise integrity-protected as required by the protocol.
5. The command is delivered through the approved communication path.
6. Acknowledgment and telemetry are collected when available.
7. The outcome is verified or left explicitly unknown pending reconciliation.
8. Mission state is updated only from suitable evidence and valid transition rules.

A successful API submission is not proof that a physical action occurred.

## 8. UC-07 — Human Takeover

**Primary actor:** Authorized pilot or remote operator  
**Supporting components:** Identity, Operating Modes, Safety, Command, Mission

1. The operator requests takeover through the approved control path.
2. The platform authenticates the operator and verifies control authority.
3. The system applies the takeover priority and transition policy.
4. Conflicting or lower-priority autonomous actions are suppressed or invalidated according to policy.
5. The transition and resulting control state are recorded.
6. The operator receives confirmation or an explicit indication that the outcome remains unresolved.

The design must account for delayed commands and communication loss; merely recording a takeover request does not prove that the physical system has accepted control.

## 9. UC-08 — Respond to an Emergency

**Primary actor:** Safety workflow or authorized operator  
**Supporting components:** Safety, Command, Mission, Telemetry, Notification

1. A defined emergency condition is detected or reported.
2. The system validates the signal to the extent required by the emergency policy.
3. The appropriate emergency workflow is activated with the required priority.
4. Applicable safe actions are evaluated and authorized.
5. Command delivery and outcome evidence are tracked.
6. Operators are notified according to escalation policy.
7. The mission enters the appropriate emergency or recovery state.
8. The incident is retained for audit and post-incident review.

The exact emergency action depends on the drone capabilities, current state, connectivity, and approved procedures.

## 10. UC-09 — Process Telemetry

**Primary actor:** Drone or connectivity adapter  
**Supporting components:** Telemetry Gateway, Kafka, Telemetry Processor, storage sinks

1. Telemetry arrives through an authenticated interface.
2. The gateway validates envelope, schema, size, and protocol constraints.
3. Accepted messages are published through the configured ingestion pipeline.
4. Consumers normalize and enrich the data.
5. Derived projections and historical objects are written to their assigned stores.
6. Processing lag, rejected messages, and failures are monitored.
7. Replay or dead-letter procedures are used where appropriate.

Duplicate delivery must not duplicate consequential business or physical actions.

## 11. UC-10 — Complete a Marketplace Reservation

**Primary actor:** Marketplace Customer  
**Supporting components:** Marketplace, Airspace, Payment Integration, Audit

1. The customer requests a quote or reservation.
2. The Marketplace service validates listing availability and commercial terms.
3. The required airspace or operational capacity workflow is initiated.
4. Payment authorization or collection follows the configured payment policy.
5. The workflow reconciles commercial and capacity state.
6. The customer receives the final outcome.
7. Unresolved partial failures enter a retry, compensation, or manual-reconciliation path.

Payment success does not establish that the mission is safe or authorized to execute.

## 12. UC-11 — Recover Mission Ownership

**Primary actor:** Regional operations or ownership coordinator  
**Supporting components:** Mission, regional coordination, persistent data stores

1. The current owner becomes unavailable or relinquishes ownership.
2. The system identifies the last authoritative mission state and ownership metadata.
3. The previous ownership lease is expired or otherwise invalidated according to protocol.
4. A new owner obtains authority using fencing or an equivalent stale-owner protection mechanism.
5. The new owner reconciles mission state, outstanding commands, and recent telemetry.
6. Execution resumes only when the required safety and ownership conditions are satisfied.

A restarted service must not regain authority merely because it still holds cached state.

## 13. Cross-Cutting Acceptance Criteria

All use cases should define:
- Authentication and authorization.
- Idempotency and concurrency behavior.
- State-transition validation.
- Timeout and partial-failure behavior.
- Audit and observability.
- Security and data-handling rules.
- Relevant safety gates.
- Automated acceptance tests and recovery evidence.

## 14. Related Documents

Use the relevant domain documents under `05-domain-specific/`, plus the workflow, API, event, safety, distributed-systems, and testing documentation as those contracts are completed.
