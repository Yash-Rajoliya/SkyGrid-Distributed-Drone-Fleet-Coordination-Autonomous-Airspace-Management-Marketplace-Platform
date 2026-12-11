# Data Retention

## 1. Purpose

This document defines a retention framework. Exact retention periods must be set by jurisdiction, contract, safety needs, data classification, and legal review; this document does not assert a universal statutory duration.

## 2. Data Classes

| Class | Examples | Policy considerations |
|---|---|---|
| Operational state | Active missions, assignments, leases | Retain while operationally required; preserve transition history as required |
| Safety and command evidence | Authorizations, signed command metadata, emergency actions | Strong auditability, integrity, restricted access |
| Raw telemetry | Position, health, diagnostics | Volume, privacy, investigation and analytics value |
| Curated history | Flight tracks and aggregates | Customer reporting, analytics, retention purpose |
| Personal/identity data | User profiles, operator links | Privacy, minimization, deletion and access rules |
| Financial records | Quotes, reservations, settlements | Contractual and jurisdiction-specific obligations |
| Security logs | Authentication and access events | Incident response and policy obligations |
| Derived analytics | Indexes, features, aggregates | Lineage, re-identification risk, rebuildability |

## 3. Policy Requirements

Every dataset must define:
- Owner and data steward.
- Purpose and classification.
- Region/residency constraints.
- Retention trigger and period.
- Legal-hold behavior.
- Deletion and verification process.
- Backup and replica treatment.
- Derived-data and index dependencies.
- Audit evidence for completion.

## 4. Retention Execution

Use scheduled, observable lifecycle workflows rather than ad hoc deletion. The workflow should identify eligible records, apply holds, remove or transform data according to policy, update manifests, and record results.

## 5. Backups and Legal Holds

Deletion from the primary store may not immediately remove copies in immutable backups or replicated archives. Policy must describe the handling of backup expiry, restoration, and post-restore deletion reconciliation.

Legal holds override routine expiration where applicable and must be auditable.

## 6. Privacy and Minimization

Collect only necessary fields. Apply pseudonymization, precision reduction, aggregation, or redaction when full fidelity is not required. Ensure derived indexes and exports do not silently retain deleted sensitive fields.

## 7. Verification

Measure records and objects processed, failed deletions, exceptions, held items, and downstream propagation. Sample verification and audit logs should support evidence that the policy was executed.

## 8. Related Documents

- `data-archival.md`
- `data-lifecycle.md`
- `s3-data-lake.md`
- `historical-flight-data.md`