
# Users and Actors

## 1. Purpose

This document defines the human and system actors that interact with the platform. Actors describe responsibilities and trust relationships; they do not automatically correspond to individual services or roles in every deployment.

## 2. Human Actors

| Actor | Primary responsibilities | Authority constraints |
|---|---|---|
| Fleet Operator | Manages fleet membership, availability, capabilities, and operational readiness | May act only on assigned fleets and permitted operations |
| Pilot / Remote Operator | Controls or supervises assigned drone operations | Must satisfy identity, certification, assignment, and jurisdictional requirements |
| Dispatcher | Creates and coordinates missions and resource assignments | Cannot override mandatory safety or authorization gates |
| Airspace Coordinator | Manages permitted airspace data, capacity, restrictions, and reservations | Authority is limited by jurisdiction and assigned administrative scope |
| Marketplace Provider | Publishes listings, manages offers, and handles commercial workflows | Commercial permissions do not confer flight authorization |
| Marketplace Customer | Searches for services, requests quotes, and creates reservations | May access only permitted resources and tenant-scoped records |
| Safety Reviewer | Reviews safety policies, exceptions, and operational evidence | Policy changes require the defined approval process |
| Operations Engineer | Monitors availability, responds to incidents, and executes runbooks | Production access is least-privilege and audited |
| Security Administrator | Manages security configuration, credentials, and access policy | Privileged actions require appropriate controls and audit records |
| Compliance / Audit Reviewer | Reviews permitted records and evidence | Read access is scoped to approved purposes |
| Platform Administrator | Manages platform configuration and deployment operations | Platform privileges do not automatically confer mission-control authority |

## 3. System Actors

| Actor | Responsibilities | Trust constraints |
|---|---|---|
| Drone | Reports telemetry and receives supported commands | Messages must be authenticated and validated according to the device protocol |
| Drone Connectivity Adapter | Bridges platform services to drone communication protocols | Must enforce protocol validation and command-delivery policy |
| Identity Provider | Authenticates users or workloads | Assertions must be validated; trust depends on configured issuer and audience |
| Payment Provider | Processes payment operations and returns provider status | Provider responses and webhooks require authentication and reconciliation |
| Weather Provider | Supplies observations or forecasts | Data must be evaluated for source, time, location, and freshness |
| Airspace Data Provider | Supplies external airspace data or restrictions | Imported data must be validated, versioned, and assigned an appropriate authority level |
| AI / Optimization Worker | Proposes routes, assignments, or operational decisions | Output is advisory until applicable policy, safety, and authorization checks pass |
| Event Consumer | Processes published events | Must validate schema, identity, and applicability; duplicates are expected where delivery is at least once |
| Monitoring System | Collects operational signals and triggers alerts | Observability data must not be treated as a source of operational authority |

## 4. Authorization Model

Authorization is enforced server-side at the service that owns the operation. The platform should combine:

- Authentication of the requesting user or workload.
- Role or permission evaluation.
- Tenant and resource scope checks.
- Domain-specific eligibility checks.
- Operational state and ownership checks.
- Additional policy and safety gates for safety-sensitive actions.

A valid login does not prove that a user is permitted to operate a particular drone, reserve particular airspace, approve a route, or issue a command.

## 5. Separation of Responsibilities

Commercial, administrative, and operational permissions must remain distinct. For example:

- A marketplace provider may manage a listing but cannot authorize a flight solely through that listing.
- A dispatcher may create a mission but cannot bypass a required pilot qualification.
- An AI worker may propose a new route but cannot authorize its own proposal.
- An operations engineer may restore infrastructure but cannot silently assume mission-control authority.
- A pilot's authority is bounded by assignment, certification, operational policy, and applicable safety constraints.

## 6. Audit Requirements

Record significant authorization decisions, privileged changes, mission transitions, operating-mode transitions, takeover requests, emergency actions, command authorization outcomes, and policy updates. Audit records should include the actor or workload identity, action, target, timestamp, outcome, and correlation context without unnecessarily copying secrets or sensitive payloads.

## 7. Related Documents

- `../01-requirements/security-requirements.md`
- `../01-requirements/human-control-requirements.md`
- `../05-domain-specific/pilot-management/`
- `../05-domain-specific/operating-modes/`
- `../05-domain-specific/safety/`
