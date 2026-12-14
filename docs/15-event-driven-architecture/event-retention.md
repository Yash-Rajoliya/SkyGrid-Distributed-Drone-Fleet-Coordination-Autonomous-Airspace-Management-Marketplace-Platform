# Event Retention

## 1. Purpose

Event retention defines how long events remain available for normal consumption, replay, investigation, and archival. Retention is a data-governance decision as well as a broker-capacity decision.

## 2. Retention dimensions

For each topic or event family, document:

- Broker retention by time and/or size.
- Whether log compaction is appropriate.
- Archive destination and format.
- Maximum supported replay horizon.
- Deduplication-ledger retention.
- Legal hold and audit requirements.
- Data classification and deletion requirements.
- Recovery-time and recovery-point expectations.
- Owner and approval process.

No universal duration is prescribed. Each value must be justified by workload, compliance, replay, and recovery needs.

## 3. Retention modes

- **Time-based retention:** Events expire after a configured duration.
- **Size-based retention:** Retention is constrained by configured storage limits.
- **Compaction:** Retains the latest record per key according to broker semantics; it is not a complete historical event archive.
- **External archival:** Stores selected event history in durable object storage for approved long-term access.

A topic may use different mechanisms only when their combined semantics are understood and documented.

## 4. Data classification

Retention follows the event's classification. Personal, confidential, security-sensitive, and location-related data may require stricter access, minimization, or deletion handling.

Avoid storing unnecessary precise drone or pilot location history in broadly accessible event streams. Where retention is required for safety or legal purposes, access and purpose must be explicit.

## 5. Replay compatibility

Retained data must remain decodable. Preserve schema metadata, event format, and relevant producer version information. A replay plan must identify missing ranges and schema dependencies.

## 6. Capacity planning

Estimate storage using measured event size, event rate, replication factor, compression ratio, retention duration, and operational overhead. Validate the estimate with representative load tests.

Capacity planning must account for burst traffic, replication recovery, rebalances, replay workloads, and archival backlogs.

## 7. Deletion and legal holds

Deletion must follow approved policy and must account for copies in retry topics, DLQs, archives, indexes, backups, and derived projections. Legal hold and safety-investigation requirements may constrain deletion and must be handled through an authorized process.

## 8. Retention mismatch risks

- If source events expire before a supported replay horizon, recovery may be impossible.
- If deduplication records expire before replay is allowed, side effects may repeat.
- If schemas are deleted while events remain, retained records may become unreadable.
- If archives are not verified, they cannot be assumed to be recoverable.
- If privacy deletion applies, replay must not silently recreate deleted data.

## 9. Verification

Regularly test archive retrieval, schema resolution, replay completeness, deletion workflows, retention configuration drift, and recovery documentation.