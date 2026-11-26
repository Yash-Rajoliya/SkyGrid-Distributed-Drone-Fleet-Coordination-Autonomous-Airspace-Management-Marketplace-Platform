# Contributing

Thank you for contributing to the Drone Fleet Coordination & Airspace Marketplace.

This project is a safety-sensitive distributed system. Contributions must preserve system correctness, authorization boundaries, deterministic safety behavior, and operational reliability.

---

## 1. Development Principles

Every contribution should prioritize:

1. Safety
2. Correctness
3. Security
4. Reliability
5. Observability
6. Scalability
7. Testability
8. Maintainability
9. Documentation consistency

Do not optimize for implementation speed at the expense of safety or distributed-system correctness.

---

## 2. Repository Organization

Major code areas include:

```text
apps/       User-facing applications
services/   Backend services
proto/      Internal RPC contracts
events/     Event schemas and topic definitions
shared/     Shared domain/infrastructure components
db/         Database migrations and database tooling
simulator/  Flight/fleet simulation
models/     AI and optimization models
infra/      Infrastructure-as-code
tests/      Cross-service testing
scripts/    Development and operational tooling
docs/       Architecture and engineering documentation

3. Branch Naming
Use descriptive branch names.

Examples:
feature/fleet-rebalancing
feature/autonomous-mission-replanning
fix/mission-ownership-race
fix/command-replay-protection
perf/telemetry-partitioning
refactor/safety-policy-engine
docs/autonomy-safety-boundaries
test/regional-failure-scenarios

Avoid:
test
changes
update
final
new

4. Commit Convention
Use conventional commit-style messages.

Examples:
feat(fleet): add battery-aware drone assignment
feat(autonomy): add supervised mission execution
fix(mission): prevent duplicate mission ownership
fix(safety): reject commands outside authorized envelope
perf(telemetry): optimize batch ingestion
refactor(planning): isolate route optimization
test(simulator): add deterministic weather scenario
docs(architecture): document regional mission ownership
chore(ci): update security scanning

Keep commits focused.

A commit should represent one logical engineering change whenever practical.
5. Safety-Critical Changes
Changes affecting any of the following require additional review:
- Safety Engine
- Command authorization
- Command signing
- Human takeover
- Emergency behavior
- Geofencing
- Altitude limits
- Separation rules
- Battery safety
- Weather constraints
- Mission ownership
- Autonomous decision execution
- Flight-control interfaces
AI-generated decisions must never bypass deterministic safety validation.

The required execution path remains:
Decision
  |
Policy
  |
Safety
  |
Authorization
  |
Signing
  |
Execution
  |
Verification

6. Human Intervention
Human takeover must remain available for authorized operators.

Changes involving human intervention must consider:
- Authentication
- Authorization
- MFA where applicable
- Command priority
- Command ordering
- Command idempotency
- Audit logging
- Operator scope
- Emergency behavior
- Recovery after takeover
Human takeover must not depend on a best-effort asynchronous AI workflow.
7. Autonomous Operations
Autonomous features must define:
- Preconditions
- Allowed actions
- Forbidden actions
- Safety boundaries
- Failure modes
- Escalation conditions
- Human intervention path
- Timeout behavior
- Recovery behavior
- Observability
- Audit requirements
Autonomous functionality must be deterministic at safety boundaries even when the planning component is probabilistic.
8. Distributed-System Requirements
Services should explicitly address:
Idempotency
Retrying an operation must not unintentionally duplicate side effects.
Ordering
Where ordering matters, use explicit sequence numbers or partitioning guarantees.
Ownership
Mission and fleet ownership must use leases/fencing where concurrent workers are possible.
Timeouts
Every external call should have bounded timeouts.
Retries
Retries must use bounded exponential backoff and avoid retry storms.
Reconciliation
Long-lived state must be recoverable through reconciliation.
Observability
Important distributed operations must expose logs, metrics, and traces.
9. API Guidelines
APIs should:
- Validate all inputs
- Authenticate requests
- Authorize resources
- Use stable resource identifiers
- Return structured errors
- Support request IDs
- Support idempotency where required
- Enforce timeouts
- Avoid leaking sensitive information
Do not expose internal implementation details through public APIs.
10. Event Guidelines
Event schemas must be:
- Versioned
- Backward compatible where possible
- Explicitly named
- Idempotency-aware
- Traceable
- Associated with a source
- Associated with a timestamp
- Associated with an event ID
Events should include sufficient metadata for distributed tracing and deduplication.

Example conceptual envelope:
eventId
eventType
eventVersion
occurredAt
regionId
source
correlationId
causationId
aggregateId
sequence
payload

11. Database Guidelines
PostgreSQL/PostGIS is the authoritative transactional store unless a documented architecture decision states otherwise.

Database changes must include:
- Migration
- Rollback consideration
- Index analysis
- Constraint analysis
- Query impact
- Concurrency analysis
Never use Redis as the authoritative store for safety-critical state.
12. Testing Requirements
Changes should include appropriate tests.
Unit
Business logic and deterministic components.
Integration
Database, Kafka, Redis, and service interactions.
Contract
API and event compatibility.
End-to-End
Complete user and mission workflows.
Simulation
Autonomous behavior and safety scenarios.
Chaos
Failure and recovery behavior.

Examples:
Kafka unavailable
Database unavailable
Redis unavailable
Planner unavailable
Safety service unavailable
Telemetry flood
Regional outage
Mission worker crash
Command replay
Network partition
Human takeover
Battery failure
GPS degradation
Weather change

13. Code Quality
Code should favor:
- Small cohesive functions
- Explicit dependencies
- Clear interfaces
- Context propagation
- Structured errors
- Deterministic behavior
- Dependency injection
- Testability
- Explicit concurrency control
Avoid:
- Global mutable state
- Hidden side effects
- Unbounded goroutines
- Unbounded queues
- Silent error handling
- Arbitrary retries
- Hard-coded secrets
- Unsafe command execution
14. Observability
Production code should expose appropriate:
- Metrics
- Structured logs
- Distributed traces
- Health checks
- Readiness checks
Important operations should include correlation identifiers.

Safety-critical decisions must produce auditable records.
15. Security
Never commit:
- Passwords
- API keys
- Private keys
- Certificates containing private material
- Cloud credentials
- Tokens
- Production database credentials
Run secret scanning before opening a pull request.

See SECURITY.md.
16. Pull Requests
Pull requests should include:
- Problem statement
- Proposed solution
- Scope
- Testing performed
- Operational impact
- Security impact
- Safety impact
- Documentation impact
- Migration requirements
For safety-sensitive changes, explicitly describe:
Safety impact:
Authorization impact:
Failure behavior:
Human takeover behavior:
Rollback strategy:

17. Review Expectations
Reviewers should evaluate:
Correctness
Does the implementation behave correctly under normal and failure conditions?
Safety
Can this change create unsafe behavior?
Security
Can authorization or command integrity be bypassed?
Reliability
What happens when dependencies fail?
Scalability
What happens as fleet size and telemetry volume increase?
Observability
Can operators understand what happened?
Documentation
Are architecture and implementation documents still consistent?
18. Local Verification
Before submitting a pull request:
make fmt
make lint
make test
make contract
make security

For infrastructure changes:
docker compose config

For integration-sensitive changes:
make dev-up
make integration
make e2e
make dev-down

19. Architecture Changes
Major architecture changes require documentation.

Examples:
- New service
- New database
- New Kafka topic family
- New ownership model
- New autonomy mode
- New safety policy
- New regional topology
- New external provider
- New persistence model
Major architectural decisions should be captured as ADRs under:
docs/adrs/

20. Documentation Consistency
When changing architecture, check:
- Service catalog
- Dependency map
- Domain model
- State machines
- Workflow catalog
- API catalog
- Event catalog
- Architecture diagrams
- Implementation matrix
- Requirements traceability
- Architecture traceability
- ADRs
Documentation must not describe behavior that the implementation does not provide unless it is explicitly marked as simulated or architecture-only.
21. Scope of Autonomous Claims
Do not describe simulated functionality as production-integrated functionality.

Use explicit terminology:
Implemented
Simulated
Architecture-only

For example:
Implemented:
  Deterministic route validation.

Simulated:
  External weather provider.

Architecture-only:
  Multi-region active-active failover.

22. Questions and Proposals
For substantial changes, open an issue before implementation when the change affects:
- Safety
- Public APIs
- Event contracts
- Database schemas
- Regional architecture
- Security boundaries
- Autonomous behavior
- Mission ownership
- Infrastructure topology