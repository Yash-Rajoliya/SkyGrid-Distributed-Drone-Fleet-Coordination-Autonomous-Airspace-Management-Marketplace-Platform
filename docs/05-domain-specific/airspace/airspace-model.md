# Airspace Model

## 1. Purpose

The Airspace Model defines the spatial, temporal, jurisdictional, and provenance information needed to evaluate a proposed drone operation consistently.

## 2. Core Model

An airspace record should identify:
- Stable entity ID and jurisdiction.
- Geometry type and coordinate reference system.
- Horizontal geometry and applicable altitude bounds.
- Altitude reference/datum and units.
- Effective start and end times.
- Classification and operational rules.
- Source authority and source identifier.
- Record version, publication time, and ingestion time.
- Validity status and supersession relationship.

## 3. Spatial Primitives

The model may represent points, lines, polygons, volumes, corridors, and bounded operational regions. Three-dimensional volumes require explicit vertical semantics; a two-dimensional intersection alone is insufficient to establish a complete flight conflict.

## 4. Time-Dependent Applicability

An entity may be published before it becomes effective or remain stored after its effective interval ends. Evaluation must compare the mission's planned interval with the record's effective interval, accounting for supported time-zone and clock semantics.

## 5. Provenance and Versioning

Every authoritative update records its origin, ingestion path, schema version, and supersession relationship. Corrections should create a new version or auditable change rather than silently rewriting the history used for prior decisions.

## 6. Spatial Queries

Use PostGIS geometry validation and appropriate spatial indexes. Query results should identify the data version and temporal filters applied. Candidate spatial matches must be followed by exact policy evaluation, including altitude, time, and rule semantics.

## 7. Acceptance Criteria

- Geometry and altitude references are explicit.
- Invalid or ambiguous geometry is rejected or quarantined.
- Historical decisions can be reproduced from retained source versions.
- Spatial-index results are treated as candidate matches, not complete authorization decisions.

## 8. Related Documents

- `airspace-zones.md`
- `corridors.md`
- `temporary-restrictions.md`
- `airspace-management.md`