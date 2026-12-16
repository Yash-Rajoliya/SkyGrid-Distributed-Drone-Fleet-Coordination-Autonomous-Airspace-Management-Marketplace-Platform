# Telemetry Observability

## 1. Purpose

This document addresses observability for drone-reported operational telemetry and platform-collected infrastructure telemetry.

These data classes must be distinguishable: infrastructure metrics describe software and hardware systems, while drone telemetry describes reported physical conditions and may be delayed, incomplete, or untrusted.

## 2. Telemetry envelope

A telemetry record should include:
- Source identity and authentication context.
- Event identifier and schema version.
- Device-reported event time.
- Platform ingestion time.
- Sequence number or equivalent ordering metadata where available.
- Position and measurement fields with units and reference systems.
- Quality, validity, and freshness indicators.
- Region and mission association when established.
- Provenance and validation status.

## 3. Freshness and ordering

Measure source-to-ingestion delay, out-of-order arrival, sequence gaps, duplicate rate, and stale telemetry. Device clocks may drift; do not assume source timestamps alone establish authoritative ordering.

## 4. Data quality

Detect impossible or inconsistent values, schema violations, missing required fields, and suspicious discontinuities. Invalid data should be quarantined or marked accordingly, not silently normalized into trusted operational state.

## 5. Operational implications

A stale position report is not proof that a drone has stopped moving. Missing battery telemetry is not proof that battery reserve is sufficient. Telemetry quality and freshness must feed the relevant authoritative safety and reconciliation workflows.

## 6. Monitoring

Track:
- Ingestion throughput and delay.
- Valid and invalid record counts.
- Duplicate and out-of-order rates.
- Sequence gaps and device connectivity.
- Telemetry freshness by operational class.
- Reconciliation backlog and unresolved outcomes.
- Storage and downstream consumer lag.

## 7. Acceptance criteria

Telemetry carries provenance, units, freshness, and validation status. Dashboards visibly distinguish device-reported facts, platform-derived estimates, and authoritative domain decisions.
