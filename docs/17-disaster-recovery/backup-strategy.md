
# Backup Strategy

## Objective

Maintain recoverable, integrity-checked copies of authoritative and operationally important data.

## Backup Scope

| Data | Protection approach | Recovery considerations |
|---|---|---|
| PostgreSQL/PostGIS | Approved snapshots plus transaction-log/WAL protection where configured | Restore to a known point; validate constraints and ownership records |
| Kafka | Replication, durable topic configuration, and explicit export where required | Replication is not a substitute for independent backups |
| Redis | Persistence only where required; otherwise rebuild from authoritative sources | Do not treat stale cache snapshots as authoritative mission state |
| S3 artifacts | Versioning, retention controls, and approved cross-region copies | Validate object integrity and access permissions |
| OpenSearch | Snapshots for required indexes or rebuild from durable sources | Reindex only from validated source data |
| Infrastructure | Version-controlled Terraform, deployment manifests, and configuration | Rebuild using reviewed, pinned versions |
| Secrets and keys | Approved secret backup and key-recovery procedures | Never place plaintext secrets in ordinary backups |
| Audit records | Durable, access-controlled, retention-governed storage | Preserve integrity, provenance, and access history |

## Backup Requirements

Every backup policy specifies:

- Data owner and classification
- Frequency and consistency boundary
- Retention and deletion policy
- Encryption and key ownership
- Regional location and jurisdiction constraints
- Integrity validation method
- Restore prerequisites
- Access controls and break-glass approval
- Last successful restore-test evidence

## Consistency

Coordinate snapshots across related datasets where cross-record consistency matters. Record snapshot identifiers, database recovery points, schema versions, event offsets where relevant, and configuration versions.

A collection of individually valid snapshots may not form a mutually consistent recovery point.

## Isolation

Protect recovery artifacts against accidental deletion, compromised production credentials, and destructive administrative actions. Apply least privilege and separate backup administration from ordinary workload identities.

## Validation

Monitor backup completion and independently test restoration. A successful backup job is not proof that data can be restored.

Recovery tests must verify record counts where meaningful, constraints, sample business invariants, object readability, and the ability to reconstruct required projections.
