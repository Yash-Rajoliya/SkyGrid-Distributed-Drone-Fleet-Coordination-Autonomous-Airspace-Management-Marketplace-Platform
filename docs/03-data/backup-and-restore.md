# Backup and Restore

## 1. Purpose

This document defines the backup and restore strategy for authoritative data, archive metadata, and required operational evidence.

## 2. Recovery Objectives

Define a recovery point objective (RPO) and recovery time objective (RTO) per service and data class. The platform's target values must be approved by service owners and validated in drills; this document does not claim that any specific RPO or RTO has already been achieved.

## 3. Backup Scope

Include:
- PostgreSQL base backups and transaction logs needed for point-in-time recovery.
- Schema migration history and critical configuration.
- S3 object data, manifests, and catalog metadata according to the protection policy.
- Kafka topic/configuration metadata and any event history not otherwise archived.
- Security and safety audit evidence.
- Infrastructure-as-code state and recovery procedures, stored securely.
- Encryption key and secret recovery processes under separate access controls.

Redis cache data is generally rebuilt from durable sources; any Redis dataset with stronger durability requirements must have its own explicit recovery design.

## 4. Restore Procedure

1. Declare the recovery incident and identify the recovery boundary.
2. Select the approved recovery point.
3. Isolate the restoration environment.
4. Restore databases and required object/catalog metadata.
5. Verify checksums, schema versions, and referential/domain invariants.
6. Restore event-processing offsets and projections according to the recovery plan.
7. Rebuild disposable caches and search indexes.
8. Reconcile missions, leases, commands, and telemetry.
9. Obtain the required operational and safety approvals.
10. Resume eligible traffic gradually and monitor error rates.

## 5. Safety Restrictions

Restoring a database does not restore the physical world. A drone may have moved, a command may have executed, or a mission may have progressed after the recovery point. Never replay commands blindly from a backup or event log.

## 6. Security

Encrypt backups, restrict restore privileges, log all restore operations, rotate credentials where exposure is possible, and periodically test key availability. Backup administrators should not automatically receive unrestricted access to decrypted operational data.

## 7. Validation

Run scheduled restore drills that verify:
- Data integrity and completeness.
- Actual RPO/RTO.
- Application compatibility.
- Archive discoverability.
- Event and projection rebuild behavior.
- Mission reconciliation and fencing.
- Security controls and audit capture.

## 8. Related Documents

- `data-replication.md`
- `data-archival.md`
- `data-lifecycle.md`
- `../04-distributed-systems/disaster-recovery.md`