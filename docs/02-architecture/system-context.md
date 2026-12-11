
# System Context

## 1. Purpose

This document defines the platform boundary, external actors, and major external systems. It establishes which responsibilities belong to the platform and which depend on integrations or operating organizations.

## 2. System Boundary

The Drone Fleet Coordination & Airspace Marketplace coordinates drone fleets, pilots, airspace reservations, mission planning, operating modes, command workflows, telemetry, and marketplace transactions.

The platform can validate and coordinate software workflows, but it does not replace the onboard flight-control system, independently guarantee physical safety, or itself confer legal authority to operate in restricted airspace.

## 3. External Actors and Systems

| External party or system | Interaction | Trust considerations |
|---|---|---|
| Fleet operators | Manage drones, fleets, and operational readiness | Authentication, authorization, tenant/resource scope |
| Pilots and remote operators | Supervise or control authorized operations | Qualification, assignment, control authority |
| Dispatchers | Create and coordinate missions | Mission permissions and state validation |
| Marketplace participants | Publish listings, request quotes, and manage reservations | Commercial permissions distinct from flight authorization |
| Identity provider | Authenticate users and workloads | Issuer, audience, signature, validity, and trust configuration |
| Payment provider | Process payment actions and provide transaction status | Authenticated callbacks and reconciliation |
| Weather provider | Provide weather observations or forecasts | Freshness, source, location, and validity |
| Airspace data provider | Supply external airspace data and restrictions | Authority, provenance, timestamps, and scope |
| Drone and connectivity systems | Exchange commands, acknowledgments, and telemetry | Device authentication, protocol validation, command integrity |
| Operations and audit teams | Monitor and review platform behavior | Least privilege, protected evidence, clear escalation |
| Relevant authorities | Define or oversee applicable operating requirements | Jurisdiction-specific requirements and approvals |

## 4. Primary Interactions

1. Users submit authorized requests through supported interfaces.
2. The platform validates identity, permissions, resource scope, and domain rules.
3. Domain services maintain authoritative state and coordinate workflows.
4. Planning and conflict components produce and evaluate candidate routes.
5. Required safety and authorization checks govern eligible commands.
6. Drone integrations exchange commands and operational observations.
7. Telemetry and domain events support monitoring, reconciliation, and history.
8. External commercial or information providers participate through defined contracts.
9. Operations and audit capabilities provide visibility into significant activity.

## 5. Trust Boundaries

Treat every external system as a distinct trust boundary. A successful connection does not establish that a message is authentic, current, authorized, or semantically valid.

Validate identity and message integrity at the integration boundary. Apply domain authorization before state changes, and apply the relevant safety checks before protected physical commands.

## 6. Failure Assumptions

External dependencies may time out, return stale data, send duplicate callbacks, or become unavailable. Drone connectivity may be interrupted, and the physical outcome of a sent command may remain unknown.

The platform must preserve this uncertainty explicitly and follow the documented retry, reconciliation, and recovery policy.

## 7. Scope of the Context Model

This context defines the system boundary and major relationships. Detailed service-to-service dependencies belong in `service-dependency-map.md`; regional topology belongs in `regional-architecture.md`; trust-zone detail belongs in `trust-boundaries.md`.
