# Historical Flight Data

## 1. Purpose

Historical flight data supports operational review, incident investigation, customer reporting, maintenance analysis, route-quality evaluation, model evaluation, and controlled simulation.

## 2. Data Contents

Depending on aircraft and mission type, a historical flight record may include:
- Flight/session identity and mission association.
- Time-indexed position and motion observations.
- Battery and health summaries.
- Command identities, sequence references, receipts, and outcomes.
- Safety decisions and emergency actions.
- Route-plan versions and deviation observations.
- Weather and airspace context references.
- Data-quality flags and source clock quality.
- Archive manifest and integrity checksums.

Only collect fields justified by operational, safety, legal, or contractual needs.

## 3. Provenance

Preserve source event IDs, producer identity, schema versions, timestamps, sequence numbers, and transformation versions. Derived datasets must reference the raw or validated sources from which they were produced.

## 4. Storage and Query

Use S3 for durable bulk history and OpenSearch or analytical processing for selected queries. Store compact flight/session metadata and archive manifests in PostgreSQL. Avoid unbounded telemetry rows in transactional mission tables.

## 5. Reconstruction

Reconstruction must distinguish:
- What the platform requested.
- What was authorized and signed.
- What was transmitted.
- What the drone acknowledged.
- What the drone reported executing.
- What was independently observed or later reconciled.

These are different facts and must not be collapsed into a single “command succeeded” flag.

## 6. Replay and Simulation

Historical replay may reproduce event processing or feed a simulation environment. Replay must be isolated from live command transports by default. Any live action initiated after replay requires a new mission context, current authorization, fresh safety evaluation, and newly signed command.

## 7. Data Quality

Flag missing intervals, duplicate records, clock drift, invalid coordinates, sequence resets, sensor gaps, and suspiciously discontinuous tracks. Preserve uncertainty rather than inventing values to fill gaps.

## 8. Retention and Access

Retention depends on regulation, customer contract, safety investigation requirements, and data classification. Restrict exact route and operator data to authorized roles and record access to sensitive flight history.

## 9. Related Documents

- `telemetry-data-model.md`
- `s3-data-lake.md`
- `data-retention.md`
- `data-archival.md`
- `../04-distributed-systems/state-reconciliation.md`