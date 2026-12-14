# Event Catalog

## 1. Purpose

The event catalog is the authoritative inventory of event contracts exposed by platform services. It identifies ownership, meaning, partitioning, sensitivity, and consumer expectations.

The catalog must be maintained with the source schemas and service implementations. An event is not considered a supported integration contract merely because a producer emits a message with a plausible name.

## 2. Catalog requirements

Each event entry must define:

- Canonical event name and business meaning.
- Owning domain and producing service.
- Triggering transaction or observation.
- Envelope and payload schema reference.
- Aggregate type and partition key.
- Ordering and freshness expectations.
- Delivery and idempotency requirements.
- Data classification and access policy.
- Retention and replay policy.
- Known consumers and operational owner.
- Compatibility and deprecation status.

## 3. Initial domain inventory

The following is a proposed logical inventory, not proof that every event is implemented.

| Event | Producer / owner | Partition key | Purpose |
|---|---|---|---|
| `DroneRegistered` | Fleet service | `drone_id` | Registration completed |
| `DroneReadinessChanged` | Fleet service | `drone_id` | Readiness assessment changed |
| `FleetMembershipChanged` | Fleet service | `fleet_id` | Membership changed |
| `PilotAuthorizationChanged` | Identity / pilot domain | `pilot_id` | Authorization status changed |
| `AirspaceRestrictionPublished` | Airspace service | `restriction_id` or spatial-domain key | Restriction became available |
| `AirspaceRestrictionWithdrawn` | Airspace service | `restriction_id` | Restriction withdrawn |
| `ReservationConfirmed` | Marketplace service | `reservation_id` | Reservation committed |
| `ReservationExpired` | Marketplace service | `reservation_id` | Reservation expired |
| `PaymentAuthorizationRecorded` | Payment integration | `payment_id` | Provider authorization result recorded |
| `MissionCreated` | Mission orchestrator | `mission_id` | Mission record created |
| `MissionAssigned` | Mission orchestrator | `mission_id` | Resource assignment committed |
| `MissionStateChanged` | Mission orchestrator | `mission_id` | Mission state transition committed |
| `MissionPlanVersioned` | Planning / mission domain | `mission_id` | Candidate or active plan version recorded |
| `MissionReconciliationRequired` | Mission orchestrator | `mission_id` | Outcome cannot be safely inferred |
| `CommandOutcomeObserved` | Trusted command / telemetry boundary | `mission_id` or `drone_id` | Command outcome evidence recorded |
| `TelemetryReceived` | Telemetry gateway | `drone_id` | Telemetry accepted for processing |
| `BatteryStateObserved` | Telemetry processor | `drone_id` | Battery observation validated |
| `ConflictDetected` | Conflict engine | `conflict_id` or defined aggregate key | Conflict candidate recorded |
| `SafetyDecisionRecorded` | Safety engine | `mission_id` or `command_id` | Safety evaluation result recorded |
| `FleetOptimizationProposed` | Optimization service | `fleet_id` | Candidate optimization produced |
| `CellHealthChanged` | Regional operations | `cell_id` | Cell operational state changed |

## 4. Event meaning rules

- Past-tense event names should describe facts, not requests.
- An event records what its producer can substantiate.
- A reservation event does not mean flight authorization was granted.
- A mission assignment event does not mean a drone has begun physical execution.
- A safety decision event must carry the decision's policy and input version references where required.
- A telemetry event must distinguish device-reported data from platform-validated observations.
- An AI recommendation event is not a safety approval.

## 5. Event ownership

Each event has one logical owner responsible for semantics and compatibility. Multiple consumers may subscribe, but consumers do not redefine the meaning of the source event.

Cross-domain facts should be published by the service that owns the authoritative transition. Derived events must be clearly identified as derived and include source provenance.

## 6. Lifecycle and governance

Event contracts move through proposed, reviewed, approved, active, deprecated, and retired states. Changes require compatibility review, consumer impact analysis, migration guidance, and an accountable owner.

A deprecation announcement must specify replacement contracts, dual-read or dual-publish expectations if any, and a retirement criterion. No fixed retirement duration is assumed globally.

## 7. Catalog validation

CI should verify that each registered event has a schema, owner, topic mapping, data classification, and compatibility policy. Runtime monitoring should detect unknown event types, invalid schemas, and unauthorized producers.

## 8. Maintenance

The catalog must be updated in the same change set as the event contract whenever practical. Generated documentation should be used where tooling supports it so the catalog cannot silently drift from the registry.