
# Event Catalog

## 1. Purpose

This catalog lists the principal domain events expected across the platform. Event names and payload fields are a proposed baseline; final schemas must be defined under the event-contract documentation and validated through compatibility tests.

Events describe facts that have occurred. They must not be used as unvalidated commands to perform arbitrary actions.

## 2. Common event envelope

Each event should contain fields equivalent to:

| Field | Purpose |
|---|---|
| `event_id` | Globally unique event identifier |
| `event_type` | Stable domain event name |
| `schema_version` | Version of the event payload contract |
| `occurred_at` | Time the domain occurrence happened |
| `published_at` | Time the event was published, if available |
| `producer` | Service or component that produced the event |
| `tenant_id` | Tenant context when applicable |
| `entity_type` | Type of entity affected |
| `entity_id` | Stable identifier of the affected entity |
| `entity_version` | Entity version or monotonic sequence where applicable |
| `correlation_id` | Identifier for the wider workflow or request |
| `causation_id` | Identifier of the event or command that caused this event |
| `trace_context` | Distributed trace propagation context where applicable |
| `payload` | Versioned domain-specific data |

Security-sensitive fields and personal data must not be added to the envelope without a clear need and appropriate access and retention controls.

## 3. Event inventory

| Domain | Event name | Meaning | Expected consumers |
|---|---|---|---|
| Identity | `identity.user.created.v1` | A user identity was created | Audit, relevant projections |
| Identity | `identity.authorization.changed.v1` | An authorization assignment or policy changed | Audit, policy consumers |
| Fleet | `fleet.drone.registered.v1` | A drone registration completed | Mission, audit, projections |
| Fleet | `fleet.drone.status_changed.v1` | A drone lifecycle or operational status changed | Mission, fleet projections |
| Fleet | `fleet.membership.changed.v1` | Fleet membership changed | Fleet views, optimization |
| Pilot | `pilot.certification.changed.v1` | Certification status or validity changed | Assignment workflows, audit |
| Pilot | `pilot.availability.changed.v1` | Pilot availability changed | Assignment workflows |
| Airspace | `airspace.restriction.published.v1` | A restriction became available to the platform | Planning, conflict, reservation |
| Airspace | `airspace.reservation.confirmed.v1` | An airspace reservation was confirmed | Mission, marketplace |
| Airspace | `airspace.reservation.cancelled.v1` | A reservation was cancelled | Mission, marketplace, audit |
| Marketplace | `marketplace.listing.published.v1` | A listing became available | Search projections |
| Marketplace | `marketplace.reservation.created.v1` | A commercial reservation was created | Airspace workflow, audit |
| Marketplace | `marketplace.payment.status_changed.v1` | Payment state changed based on provider evidence | Marketplace reconciliation |
| Marketplace | `marketplace.settlement.completed.v1` | A settlement workflow completed | Reporting, audit |
| Mission | `mission.created.v1` | A mission was created | Mission projections, audit |
| Mission | `mission.validated.v1` | Mission prerequisites were evaluated successfully | Assignment workflow |
| Mission | `mission.assigned.v1` | Mission resources were assigned | Command workflow, telemetry views |
| Mission | `mission.state_changed.v1` | Mission state changed | Projections, audit, notifications |
| Mission | `mission.replanned.v1` | A replacement plan was accepted into mission state | Command workflow, audit |
| Planning | `planning.route.proposed.v1` | A candidate route was generated | Mission, conflict, safety |
| Planning | `planning.route.approved.v1` | A route passed its required approval workflow | Mission, command workflow |
| Conflict | `conflict.detected.v1` | A potential conflict was identified | Planning, mission, operations |
| Conflict | `conflict.resolution_proposed.v1` | A resolution candidate was generated | Planning, safety, mission |
| Safety | `safety.evaluation.completed.v1` | A safety evaluation reached a recorded outcome | Command workflow, audit |
| Safety | `safety.action.required.v1` | A defined safety condition requires action | Mission, command, operations |
| Command | `command.authorized.v1` | A command passed required authorization and validation | Command delivery |
| Command | `command.delivery_status_changed.v1` | Delivery status changed | Mission, operations |
| Command | `command.outcome_verified.v1` | Evidence supports a verified command outcome | Mission, audit |
| Autonomy | `autonomy.mode_transitioned.v1` | An operating-mode transition was accepted | Mission, audit |
| Autonomy | `autonomy.takeover_requested.v1` | An authorized takeover workflow was initiated | Command, mission, operations |
| Telemetry | `telemetry.observation.received.v1` | A telemetry observation was accepted at ingestion | Telemetry processing |
| Telemetry | `telemetry.anomaly.detected.v1` | A configured anomaly detector reported a condition | Operations, mission where relevant |
| Operations | `operations.alert.raised.v1` | A defined operational alert was raised | Notification, incident tooling |
| Audit | `audit.recorded.v1` | An audit record was committed | Audit consumers, compliance exports |

## 4. Event design rules

- Use past-tense or clearly factual event names.
- Publish only after the underlying state change is durably committed, using a transactional outbox or equivalent reliability mechanism where required.
- Make consumers idempotent.
- Define partition keys based on the entity or ordering boundary that requires ordering.
- Do not assume global ordering across partitions or topics.
- Include schema version and stable identifiers.
- Avoid embedding large historical datasets in events; reference durable objects where appropriate.
- Distinguish an event occurrence from a desired action or command.
- Treat event payloads as untrusted input at consumer boundaries.

## 5. Delivery and recovery

Consumers must document retry policy, duplicate handling, dead-letter behavior, replay safety, and projection rebuilding. Replaying an event must not repeat a non-idempotent physical action or financial side effect.

If an event is used to trigger an external action, that action must pass its own current authorization and safety checks.

## 6. Event ownership

Each event type must have one accountable producer. Consumers may derive projections, but must not reinterpret an event to claim authority over another service's domain state.

Changes to event semantics require compatibility review and updates to schemas, producer/consumer contracts, tests, and this catalog.
