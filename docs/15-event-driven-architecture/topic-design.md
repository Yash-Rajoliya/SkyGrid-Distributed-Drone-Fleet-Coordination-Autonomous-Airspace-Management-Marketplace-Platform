# Topic Design

## 1. Purpose

Kafka topics provide named, partitioned event streams with explicit ownership, access control, retention, and operational policies.

Topic design must balance ordering, parallelism, retention cost, tenant isolation, and consumer independence. Topic count and partition count must be driven by measured workload and operational constraints rather than arbitrary global defaults.

## 2. Naming convention

Use a documented naming convention such as:

`<environment>.<region>.<domain>.<event-family>.<version>`

Example:

`prod.region-a.missions.lifecycle.v1`

The exact naming convention is a platform configuration decision. Names must avoid secrets, personal data, and unstable implementation details.

## 3. Logical topic families

| Topic family | Example content | Primary considerations |
|---|---|---|
| Fleet lifecycle | Registration and readiness changes | Per-drone ordering and authoritative source |
| Mission lifecycle | Mission state and assignment facts | Per-mission ordering |
| Airspace updates | Restriction and corridor changes | Freshness, provenance, versioning |
| Telemetry | Device observations and derived signals | High throughput, bounded payloads |
| Conflict and safety | Conflict candidates and safety decisions | Policy versions, criticality, controlled access |
| Marketplace | Reservation and payment facts | Idempotency and reconciliation |
| Operations | Health and infrastructure events | Retention and alert noise |
| Retry | Delayed or retried processing | Bounded retries and retry metadata |
| Dead letter | Messages requiring investigation | Restricted access and remediation audit |

The table is a logical taxonomy, not a requirement to create exactly one topic per row.

## 4. Topic ownership

Every topic must define:

- Owning service or platform team.
- Approved producer identities.
- Consumer groups and service owners.
- Schema and compatibility policy.
- Partition key and ordering scope.
- Replication and durability settings.
- Retention and size limits.
- Classification and access-control policy.
- Retry and dead-letter policy.
- Monitoring, alerting, and runbook links.

## 5. Partition count

Partition count is selected using expected write throughput, consumer parallelism, key distribution, broker capacity, and future growth. More partitions increase parallelism but also add metadata, file handles, leader management, and operational overhead.

Changing partition count can change the partition selected for a key and thereby affect ordering across the old and new layout. Critical aggregate ordering requirements must be reviewed before expansion or key-strategy changes.

## 6. Retention profiles

Retention differs by event category:

- High-volume telemetry may use shorter broker retention plus governed archival.
- Control-plane lifecycle events may require longer replay windows.
- Sensitive data may require restricted retention or earlier deletion.
- Audit evidence follows its separate legal and security policy.

No universal retention duration is assumed. The configured period must be recorded per topic and aligned with replay and regulatory needs.

## 7. Access control

Use least-privilege producer and consumer ACLs. A service should not receive broad write access to unrelated domains. Administrative topic operations must be separated from application publishing.

## 8. Topic lifecycle

Topic creation, configuration changes, partition expansion, deprecation, and deletion are reviewed and preferably managed through infrastructure as code. Deletion requires confirmation that retention, legal hold, replay, and downstream dependencies have been addressed.

## 9. Capacity and overload

Monitor broker storage, partition skew, request rates, replication health, consumer lag, and retention growth. Apply backpressure and bounded buffering at producers. Do not allow unbounded queues to convert an event outage into uncontrolled memory or storage exhaustion.

## 10. Validation

Automated checks should compare topic configuration with the catalog and detect missing ownership, insecure ACLs, unapproved retention, absent schema policies, and unsupported producer access.