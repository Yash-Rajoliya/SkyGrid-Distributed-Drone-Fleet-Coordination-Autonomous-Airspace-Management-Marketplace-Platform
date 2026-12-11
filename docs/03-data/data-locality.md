# Data Locality

## 1. Purpose

Data locality places operational data near the services and physical operations that use it. It reduces unnecessary cross-region dependencies and supports regional autonomy, residency, and fault isolation.

## 2. Locality Principles

- Mission operational state belongs to its assigned region.
- High-volume telemetry is ingested and processed regionally where feasible.
- Global directories hold routing and discovery metadata rather than duplicate mission authority.
- Cross-region transfer is explicit and auditable.
- Safety-critical decisions should not depend on an unavailable remote region when valid local inputs are sufficient.
- Local autonomy is conditional on valid authorization, policy, and safety state.

## 3. Regional Data Categories

Regional data may include mission state, local command sequence state, telemetry streams, airspace restrictions, reservation references, and regional audit evidence. Global data may include identity references, tenant configuration, service discovery, policy distribution, and aggregated reporting metadata.

The exact split depends on data residency obligations and operational design.

## 4. Cross-Region Reads

A cross-region read must specify its purpose, authorization, freshness requirement, and behavior when the remote region is unreachable. Cached global summaries may support discovery but cannot replace fresh regional authority for command decisions.

## 5. Cross-Region Transfers

Transfers must use a protocol that identifies the source owner, destination owner, entity version, transfer epoch, and completion evidence. The source is fenced before the destination becomes authoritative. A transfer timeout must not result in two valid owners.

## 6. Degraded Operation

During a global control-plane outage, a regional cell may continue explicitly approved local workflows while cached authorization and policy remain valid. Expired credentials, stale safety constraints, or uncertain mission ownership require a safe degraded mode.

## 7. Related Documents

- `data-sharding.md`
- `data-replication.md`
- `../02-architecture/regional-architecture.md`
- `../04-distributed-systems/regional-failover.md`