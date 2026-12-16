# Dashboards

## 1. Purpose

Dashboards provide role-appropriate views of platform health, service performance, operational outcomes, and unresolved risk.

Dashboards are diagnostic tools, not authoritative sources for mission state or command authorization.

## 2. Recommended dashboards

### Platform overview
- Global and regional service status.
- Request traffic, latency, errors, and saturation.
- Active incidents and SLO status.
- Dependency and observability pipeline health.

### Regional cell health
- Ownership and fencing status.
- Database and broker health.
- Consumer lag and oldest-message age.
- Mission workflow and reconciliation backlog.
- Regional degraded-mode status.

### Mission operations
- Mission counts by state.
- Assignment and completion latency.
- Replanning, recovery, and cancellation trends.
- Missions with unknown or indeterminate outcomes.

### Command and safety
- Safety-gate outcomes.
- Command authorization and signature failures.
- Expired and duplicate command rejection.
- Pending acknowledgments and reconciliation.
- Stale telemetry and unresolved conflicts.

### AI and optimization
- Inference latency, errors, and cost.
- Model version and rollout status.
- Fallback and circuit-breaker activity.
- Proposal acceptance and deterministic rejection.
- Model drift and evaluation status.

### Business and marketplace
- Demand, assignment, fulfillment, utilization, and settlement indicators.
- Definitions and exclusions for business rates.
- Regional and service-tier comparisons.

## 3. Dashboard design

Use consistent time zones, units, labels, and severity conventions. Show the evaluation window, last update, and data freshness. Include links to relevant traces, logs, runbooks, and incident records.

Avoid high-cardinality labels, overly dense panels, and ambiguous green indicators that imply safety based only on service health.

## 4. Access control

Apply role-based access and tenant boundaries. Restrict sensitive flight histories, operator identities, and detailed security events to authorized viewers.

## 5. Acceptance criteria

Each operational dashboard has an owner, documented panels, trustworthy data sources, and links to investigation workflows. Critical views visibly distinguish healthy, degraded, unknown, and recovery-required states.
