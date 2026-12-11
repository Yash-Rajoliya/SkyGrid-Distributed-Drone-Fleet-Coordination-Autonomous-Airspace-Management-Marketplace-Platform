
# Terminology

## 1. Purpose

This document defines language conventions for architecture, domain, implementation, and operational documentation. The goal is to prevent similar terms from being used interchangeably when they represent different states or authorities.

## 2. Platform and Architecture Terms

| Term | Meaning |
|---|---|
| Global control plane | Capabilities that coordinate cross-region policy, administration, or visibility where required |
| Regional cell | An operationally bounded deployment and ownership unit intended to isolate faults and scale independently |
| Control plane | Components responsible for coordination, configuration, policy, and management functions |
| Data plane | Components that process operational requests, telemetry, and execution-related traffic |
| System of record | The authoritative persistent owner of a defined category of data |
| Derived projection | A read-oriented representation built from authoritative records or events |
| Ephemeral state | State that can be discarded or reconstructed under a documented recovery policy |
| Domain owner | The service or domain accountable for the authoritative lifecycle of an entity |
| Fencing token | A monotonically changing or otherwise verifiable ownership value used to reject stale owners |
| Reconciliation | Comparing known state and evidence to resolve incomplete or inconsistent workflow outcomes |

## 3. Mission and Airspace Terms

| Term | Meaning |
|---|---|
| Mission | A defined operation with goals, constraints, resources, and lifecycle state |
| Mission plan | A versioned description of intended execution |
| Route | A candidate or approved spatial-temporal path for a mission |
| Corridor | A defined passage or region with applicable operational constraints |
| Airspace reservation | A time- and scope-bounded allocation of airspace capacity |
| Conflict | A detected incompatibility between operations, routes, reservations, or constraints |
| Replanning | Producing and evaluating a replacement plan when the existing plan is no longer suitable |
| Outcome verification | Establishing the result of an operation using appropriate evidence |

## 4. Safety and Autonomy Terms

| Term | Meaning |
|---|---|
| Decision proposal | A candidate decision produced by a planner, optimizer, model, or human workflow |
| Safety evaluation | Evaluation of applicable safety rules against relevant inputs and policy |
| Authorization | A decision that an actor or workflow has permission to perform an operation |
| Command | An instruction intended for a drone or controller |
| Command delivery | Transmission of a command through the communication path |
| Command acknowledgment | Evidence that a receiving component acknowledged a message |
| Verified outcome | A result supported by the evidence required by the command or mission contract |
| Human takeover | An authorized workflow that transfers or prioritizes control to a human |
| Emergency preemption | A defined priority mechanism for emergency actions over lower-priority work |
| Fully autonomous mode | An operating mode that does not require continuous human input for every decision, while remaining constrained by policy and safety controls |

## 5. Distributed Messaging Terms

| Term | Meaning |
|---|---|
| Event | A statement that a domain occurrence happened |
| Command message | A request for an action, distinct from an event reporting a fact |
| Idempotency | A property allowing repeated requests to avoid repeating the intended effect |
| At-least-once delivery | A delivery model in which duplicates may occur |
| Dead-letter queue (DLQ) | A destination for messages that cannot be processed under the normal policy |
| Consumer lag | The delay or backlog between available events and completed consumption |
| Event replay | Reprocessing previously recorded events under controlled conditions |
| Outbox pattern | A method for reliably publishing events associated with a committed database transaction |

## 6. Normative Language

When requirements use the terms **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT**, or **MAY**, they express the intended strength of the requirement:

- **MUST / MUST NOT:** mandatory within the stated scope.
- **SHOULD / SHOULD NOT:** recommended unless a documented rationale justifies an alternative.
- **MAY:** optional behavior.

These words should be used deliberately and consistently in requirement documents and API contracts.

## 7. Naming Rules

- Use stable domain nouns for entities.
- Use past-tense factual names for events.
- Distinguish a request from its resulting state transition.
- Distinguish proposed, validated, approved, delivered, and completed states.
- Avoid using “real time” without an associated latency or freshness expectation.
- Avoid calling a component “safe,” “highly available,” or “production-ready” without defined acceptance criteria and evidence.
