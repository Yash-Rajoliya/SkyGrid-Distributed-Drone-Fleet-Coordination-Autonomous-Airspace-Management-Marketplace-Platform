# Dead-Letter Queues

## 1. Purpose

Dead-letter queues (DLQs) isolate events that cannot be processed successfully under the normal bounded retry policy. They preserve evidence for investigation and controlled recovery without blocking unrelated work indefinitely.

A DLQ is not a place to discard difficult events or an automatic authorization to replay them.

## 2. Failure classification

Classify failures before deciding whether to retry or dead-letter.

| Failure type | Typical handling |
|---|---|
| Temporary network or dependency failure | Bounded retry with backoff |
| Rate limit or transient capacity exhaustion | Respect retry hints and backpressure |
| Invalid schema or malformed envelope | Quarantine and alert |
| Unauthorized producer or invalid signature where required | Security incident path |
| Permanent domain validation failure | DLQ or explicit rejected outcome |
| Missing required aggregate version | Defer, rebuild, or reconcile |
| External effect with uncertain outcome | Reconciliation workflow, not blind retry |
| Expired event | Apply domain-specific expiry policy |

## 3. Retry policy

Retries must be bounded by attempt count, elapsed time, event expiry, and dependency policy. Backoff should include jitter. Avoid rapid retry loops that amplify a downstream outage.

Use retry topics or scheduler-based retries when delay is needed. Moving an event between topics may change ordering, so the design must document how per-aggregate ordering is preserved or intentionally relaxed.

## 4. DLQ metadata

Preserve, where policy permits:

- Original event ID and event type.
- Original topic, partition, and offset.
- Original schema ID/version.
- Failure category and sanitized error details.
- First and most recent failure timestamps.
- Attempt count.
- Consumer group and handler version.
- Correlation and trace identifiers.
- Replay or remediation references.

Avoid copying sensitive payloads into less-protected operational topics. Where required, store an encrypted payload or restricted reference.

## 5. Operational workflow

1. Alert the owning team when DLQ growth or critical-message dead-lettering crosses the approved threshold.
2. Identify whether the cause is code, schema, data, dependency, authorization, or capacity.
3. Determine whether the source event remains valid and within its business expiry.
4. Fix the root cause or create a reviewed transformation.
5. Select a bounded replay scope.
6. Validate idempotency and ordering behavior.
7. Replay through the controlled tooling.
8. Verify resulting state and close the remediation record.

## 6. Safety-sensitive messages

Messages related to safety, airspace, mission control, or physical command outcomes require domain-owner review before replay. A dead-lettered command request must not be sent to a drone merely because the message has become processable. Current authorization, ownership, expiry, and safety must be re-evaluated.

## 7. DLQ security

Restrict payload access, use encryption, audit reads and replays, and set retention based on investigation and legal requirements. DLQs can contain malformed or attacker-controlled content; viewers and processors must treat it as untrusted data.

## 8. Monitoring

Track DLQ count and age, failure categories, retry attempts, oldest unresolved event, replay outcomes, and events nearing expiry. Alert on critical contract failures even when the total DLQ volume is small.

## 9. Acceptance criteria

Test poison messages, dependency outages, malformed payloads, expired events, DLQ access restrictions, ordering implications, replay authorization, and remediation audit trails.