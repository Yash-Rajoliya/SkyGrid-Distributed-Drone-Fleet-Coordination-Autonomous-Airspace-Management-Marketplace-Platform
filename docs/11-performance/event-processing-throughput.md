# Event Processing Throughput

## 1. Purpose

Define the capacity model for Kafka-backed processing, enrichment, projections and downstream event consumers.

## 2. Processing Model

Measure each consumer group independently. A topic's ingress rate, one consumer group's processing rate and the end-to-end business completion rate are distinct metrics.

## 3. Key Variables

- Partition count and key distribution.
- Consumer instance count and per-partition concurrency.
- Handler CPU, allocation and I/O cost.
- Batch size and batching delay.
- Broker fetch configuration and network throughput.
- Database writes per event.
- Retry rate and dead-letter volume.
- Serialization/deserialization cost.
- Duplicate delivery and idempotency-check cost.

## 4. Scaling Consumers

Adding consumer instances helps only when additional partitions and downstream capacity are available. Instances beyond the useful partition concurrency may add overhead without increasing throughput.

Monitor partition skew and the hottest partition, not only aggregate lag.

## 5. Handler Design

Keep handlers bounded and idempotent. Batch independent writes when the atomicity model permits it. Separate expensive enrichment from critical state transitions. Use bounded worker pools and explicit concurrency limits.

## 6. Error Handling

Classify transient, permanent, malformed and semantically unsafe events. Use bounded retries and a dead-letter workflow with ownership, retention and replay controls. A dead-letter event must remain traceable to its original identity and processing attempt.

## 7. Lag Drain

If arrival rate is `λ` and sustainable processing rate is `μ`, backlog can drain only while `μ > λ`. Approximate drain time for backlog `B` is `B / (μ - λ)`, assuming stable rates and no other bottlenecks.

Use this as a planning estimate, not a service guarantee.

## 8. Validation

Test partition skew, consumer restarts, duplicate delivery, poison events, downstream throttling and replay. Confirm that increasing throughput does not violate ordering, state versioning or idempotency requirements.