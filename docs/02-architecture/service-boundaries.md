
# Service Boundaries

## 1. Purpose

This document establishes rules for defining and enforcing boundaries between services.

A service boundary defines responsibility for domain behavior, authoritative state, access control, published contracts, and operational accountability.

## 2. Boundary Requirements

Every service MUST document:
- Purpose and non-responsibilities.
- Owned domain entities and state transitions.
- Authoritative datastore and write paths.
- Public and internal API contracts.
- Produced and consumed event types.
- Authentication and authorization requirements.
- Configuration and secret dependencies.
- SLOs, health checks, and failure behavior.
- Recovery, migration, and operational procedures.

## 3. Data Boundary

A service must be the designated authority for its assigned entities. Other services must not directly mutate its database tables.

Cross-domain workflows should use APIs or events and persist the orchestration state needed for recovery.

Shared infrastructure does not imply shared business authority. For example, several services may use PostgreSQL while retaining separate schemas, permissions, migrations, and domain ownership.

## 4. API Boundary

An API must define its owner, request and response schemas, error semantics, authorization, idempotency, timeout, and compatibility rules.

Internal implementation details and database structures must not be exposed as stable public contracts without explicit design approval.

## 5. Event Boundary

An event producer owns the event's semantics and schema evolution. Consumers must validate the contract and tolerate the delivery behavior promised by the transport.

Events should report domain facts, not serve as a mechanism for bypassing the owning service's command and authorization interfaces.

## 6. Security Boundary

Each service must validate the identity and authority of callers. Network location or the presence of a service-mesh identity alone does not establish permission to perform a domain operation.

Service-to-service access should use scoped workload identities and least-privilege permissions.

## 7. Boundary Violations

Examples include:
- Direct writes into another service's tables.
- Shared business logic with conflicting validation rules.
- Circular synchronous dependencies.
- Events that imply authority not granted by the producer.
- Unowned data copied into multiple writable stores.
- Cross-tenant access through background jobs.
- AI or planning components invoking commands outside the approved safety path.

## 8. Boundary Review

Review boundaries when introducing new entities, moving ownership, splitting a service, changing a contract, adding a datastore, or expanding a service's permissions.

## 9. Acceptance

A boundary is accepted when ownership is unambiguous, contracts are documented, and unauthorized cross-boundary mutation can be prevented and tested.
