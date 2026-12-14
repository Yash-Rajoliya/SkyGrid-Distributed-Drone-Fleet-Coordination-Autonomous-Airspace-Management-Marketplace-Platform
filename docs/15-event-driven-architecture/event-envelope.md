# Event Envelope

## 1. Purpose

The event envelope provides consistent metadata for routing, validation, observability, deduplication, authorization, and replay across domain event types.

The envelope is a contract. Each implementation must select a serialization format and enforce the required fields at producer and consumer boundaries.

## 2. Required metadata

| Field | Meaning | Rules |
|---|---|---|
| `event_id` | Globally unique event identifier | Immutable across redelivery and replay of the same event |
| `event_type` | Semantic event name | Stable, documented, version-independent meaning |
| `schema_version` | Payload schema version | Must resolve to a registered schema |
| `occurred_at` | Time the domain fact occurred | UTC timestamp with explicit precision |
| `published_at` | Time publication was attempted or confirmed, as defined by the contract | Must not be confused with occurrence time |
| `producer` | Logical producer service | Must match authenticated producer identity |
| `source_region` | Region where the event originated | Required for regional domain events |
| `aggregate_type` | Type of entity whose state changed | Required when event concerns an aggregate |
| `aggregate_id` | Entity identifier | Used as a partition key where appropriate |
| `aggregate_version` | Version of aggregate state associated with the event | Monotonic within the aggregate contract |
| `correlation_id` | End-to-end business operation identifier | Propagated through related operations |
| `causation_id` | Identifier of the direct triggering event or command | Optional when no causative record exists |
| `trace_context` | Distributed tracing propagation metadata | Validated and treated as untrusted input |
| `data_classification` | Classification of payload data | Drives access, retention, and redaction policy |
| `payload` | Domain-specific event body | Must conform to the registered schema |

Additional fields may be defined for a specific domain, including `mission_id`, `fleet_id`, `drone_id`, `sequence_number`, or `ownership_epoch`. These fields must not be added universally unless their semantics apply to the event.

## 3. Illustrative envelope

The following is a conceptual JSON representation. Exact field names, optionality, and timestamp formats must be fixed by the implemented schema.

```json
{
  "event_id": "evt_01JEXAMPLE",
  "event_type": "MissionAssigned",
  "schema_version": 1,
  "occurred_at": "2026-10-11T10:15:30.125Z",
  "published_at": "2026-10-11T10:15:30.180Z",
  "producer": "mission-orchestrator",
  "source_region": "region-a",
  "aggregate_type": "mission",
  "aggregate_id": "mission-example",
  "aggregate_version": 12,
  "correlation_id": "corr_example",
  "causation_id": "cmd_example",
  "trace_context": {
    "traceparent": "00-example"
  },
  "data_classification": "internal",
  "payload": {
    "assignment_version": 3,
    "resource_assignment_status": "confirmed"
  }
}
```

The values are illustrative, not production credentials, real identifiers, or a normative serialization example.

## 4. Time semantics

- `occurred_at` records the domain event's occurrence time according to the producer's defined clock source.
- `published_at` records a defined publication milestone.
- Broker append time and consumer processing time should be captured separately where needed.
- Telemetry may carry device event time and platform ingestion time. Consumers must account for clock skew, delayed connectivity, and invalid device clocks.
- Timestamps alone do not establish causal order.

## 5. Identity and deduplication

`event_id` identifies one logical event. Retries and redelivery retain the same ID. A genuinely new domain fact receives a new ID.

A replay tool should preserve the original event ID for deduplication and attach replay-run metadata outside the immutable source event or in a separately defined replay wrapper. If a transformation deliberately creates a new logical event, it must receive a new ID and retain provenance to its source event.

## 6. Aggregate versions and sequences

`aggregate_version` supports optimistic validation and stale-event detection when the domain guarantees a monotonic aggregate version. A domain-specific sequence number may be required for command or telemetry streams.

Do not compare unrelated aggregate versions as if they shared a global sequence. A version gap must trigger the consumer's documented recovery behavior rather than an assumption that missing events are harmless.

## 7. Validation

Before processing, consumers validate:

1. Envelope structure and required fields.
2. Schema identifier and compatibility.
3. Authenticated producer identity and topic authorization.
4. Event type and allowed source.
5. Timestamp bounds and domain freshness.
6. Aggregate identity, version, sequence, and ownership metadata when applicable.
7. Data classification and permitted handling.
8. Payload size and resource limits.

## 8. Security and privacy

Trace metadata and identifiers are untrusted input. Payloads must not contain secrets, access tokens, signing keys, or unnecessary personal data. Sensitive operational details require domain-specific access controls and retention policies.

## 9. Compatibility

The envelope itself is versioned and governed. Adding a field requires a compatibility assessment. Consumers must safely handle unknown optional fields; unknown required semantics must not be silently ignored.

The event envelope standard does not replace domain-specific schema validation or command authorization.