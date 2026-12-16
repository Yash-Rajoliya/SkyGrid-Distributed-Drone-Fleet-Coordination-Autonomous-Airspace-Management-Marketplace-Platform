
# Recovery Objectives

## Purpose

Define how recovery time objectives (RTOs) and recovery point objectives (RPOs) are specified, measured, and approved.

## Definitions

- **RTO:** Maximum approved duration for restoring a defined service capability after a qualifying disruption.
- **RPO:** Maximum approved amount of data loss, expressed as elapsed time or a workload-specific recovery boundary.
- **Recovery capability:** A precisely defined service operation, not merely a running process.
- **Recovery evidence:** Timestamped records demonstrating restoration and validation.

## Objective Register

Maintain a deployment-specific register with the following fields:

| Field | Meaning |
|---|---|
| Service/capability | Exact operation being recovered |
| Criticality tier | Approved business and safety classification |
| RTO | Approved recovery duration |
| RPO | Approved data-loss boundary |
| Measurement start | Incident or outage timestamp definition |
| Measurement end | Validated service-restoration condition |
| Dependencies | Data, identity, networking, and safety prerequisites |
| Owner | Accountable service owner |
| Test frequency | Approved recovery-exercise interval |
| Evidence | Test report, metrics, logs, and approvals |

Do not populate targets from assumptions or vendor marketing values.

## Capability-Specific Measurement

Measure control-plane restoration separately from:

- Availability of authenticated APIs
- Read/write readiness of authoritative databases
- Event-processing recovery and backlog drain
- Freshness of fleet and airspace projections
- Recovery of mission orchestration
- Safe eligibility to issue commands
- Recovery of analytics and historical queries

A healthy API does not imply that mission execution is safe.

## RPO Considerations

An RPO must account for the actual persistence and replication configuration of each data store. For each critical record type, define whether loss is acceptable, whether the record can be reconstructed, and what reconciliation evidence is required.

Physical command records, ownership epochs, safety decisions, and audit evidence require stricter handling than disposable cache entries.

## Approval and Review

Business continuity, platform engineering, data owners, security, and safety stakeholders approve objectives according to the organization's governance process.

Reassess objectives after architectural changes, new regions, new command pathways, retention changes, or failed recovery exercises.
