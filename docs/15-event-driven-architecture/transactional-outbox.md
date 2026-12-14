# Transactional Outbox

## 1. Purpose

The transactional outbox prevents a service from committing a database state change while silently losing the event intended to announce that change.

The business update and outbox insertion occur in the same database transaction. A separate publisher delivers committed outbox records to Kafka.

## 2. Logical schema

A representative outbox record contains:

- `outbox_id`: unique record identifier.
- `event_id`: stable logical event identifier.
- `aggregate_type` and `aggregate_id`.
- `aggregate_version`, where applicable.
- `event_type` and `schema_version`.
- `payload` or a reference to the serialized payload.
- `created_at`.
- `published_at`, if published.
- `attempt_count` and `last_error`, subject to security-safe logging.
- Optional lease or claim metadata for concurrent publishers.

The exact schema, indexes, retention, and partitioning are defined per service and measured workload.

## 3. Write transaction

Within one database transaction:

1. Validate the domain transition.
2. Update authoritative business state.
3. Insert the event record into the outbox.
4. Commit both together.

If the transaction rolls back, neither the state transition nor its outbox event becomes visible as committed.

## 4. Publication loop

1. Claim eligible outbox records using a concurrency-safe mechanism.
2. Publish the event with its stable `event_id`.
3. Wait for the configured broker acknowledgement.
4. Mark the outbox record as published or advance the publication checkpoint.
5. Retry uncertain or failed publication according to a bounded policy.
6. Alert on persistent failures and oldest-record age.

Multiple publisher instances may be used, but claim ownership, lease expiry, and crash recovery must be designed to avoid lost records. Duplicate publication remains possible and is expected.

## 5. Ordering

If events must be published in aggregate order, the publisher must preserve the relevant aggregate sequence. Parallel publication must not reorder dependent events for the same aggregate.

Possible implementations include aggregate-keyed dispatch, per-aggregate sequencing, or another proven serialization strategy. The implementation must be load-tested and verified under retries and publisher restarts.

## 6. Cleanup

Published outbox records may be archived or deleted only after the required audit, debugging, and recovery window has elapsed. Cleanup must not remove unpublished or unresolved records.

## 7. Alternatives and limits

A direct database write followed by a separate Kafka publish is vulnerable to a crash between the two operations. Broker transactions alone do not atomically include a PostgreSQL transaction.

CDC-based publication may be used if its durability, ordering, schema mapping, operational ownership, and recovery characteristics satisfy the same contract.

## 8. Failure cases

| Failure | Required behavior |
|---|---|
| Database transaction fails | No committed business update or outbox event |
| Publisher unavailable | Outbox accumulates within monitored bounds |
| Broker unavailable | Retain pending records and retry |
| Publish succeeds but publisher crashes before marking | Duplicate publication is possible |
| Invalid schema | Isolate the record, alert, and preserve recoverable evidence |
| Oldest pending record exceeds policy | Alert and apply the defined operational response |

## 9. Security

Outbox payloads inherit the event's classification. Database access, logs, and operational tooling must not expose sensitive payloads to unauthorized operators.

## 10. Acceptance criteria

Test transaction atomicity, duplicate publication, publisher concurrency, aggregate ordering, broker outage, poison records, cleanup safety, and backlog recovery.