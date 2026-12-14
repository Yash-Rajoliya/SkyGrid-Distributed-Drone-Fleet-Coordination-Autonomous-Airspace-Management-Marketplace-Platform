
# Webhook Delivery

## 1. Overview

Webhook Delivery defines how the platform sends event notifications to registered external systems.

Webhooks allow partners and enterprise customers to react to platform events without continuously polling APIs.

Webhook delivery is asynchronous and generally provides at-least-once delivery semantics.

Consumers must therefore tolerate duplicate and out-of-order notifications.

## 2. Objectives

- Provide reliable event notifications.
- Authenticate webhook deliveries.
- Prevent payload tampering.
- Support retries and backoff.
- Handle duplicate deliveries.
- Isolate unavailable consumers.
- Provide delivery visibility.
- Support endpoint registration and revocation.

## 3. Architecture

Logical components include:

| Component | Responsibility |
|---|---|
| Event Producer | Publishes domain events. |
| Event Router | Selects eligible webhook subscriptions. |
| Subscription Registry | Stores endpoint and event configuration. |
| Delivery Queue | Holds pending webhook deliveries. |
| Webhook Dispatcher | Sends HTTP requests. |
| Signature Service | Signs webhook payloads. |
| Retry Scheduler | Schedules retry attempts. |
| Dead-Letter Store | Preserves exhausted deliveries. |
| Delivery Tracker | Records delivery status. |

## 4. Subscription Registration

A subscription should contain:

- Subscription ID.
- Partner or tenant ID.
- Endpoint URL.
- Selected event types.
- Secret reference.
- Subscription status.
- Creation timestamp.
- Last verification timestamp.
- Delivery configuration.

Endpoint registration should include ownership verification and security checks.

## 5. Supported Event Categories

Examples include:

- `mission.created`
- `mission.status_changed`
- `mission.completed`
- `mission.failed`
- `fleet.status_changed`
- `drone.registered`
- `reservation.created`
- `reservation.cancelled`
- `marketplace.order.updated`

These names are illustrative. The authoritative event catalog defines the actual event names and schemas.

## 6. Event Envelope

Example:

```json
{
  "eventId": "event-123",
  "eventType": "mission.status_changed",
  "eventVersion": "1",
  "occurredAt": "2026-12-15T10:00:00Z",
  "publishedAt": "2026-12-15T10:00:02Z",
  "tenantId": "tenant-456",
  "regionId": "region-1",
  "resourceId": "mission-789",
  "correlationId": "corr-123",
  "data": {
    "previousStatus": "PLANNING",
    "currentStatus": "ACTIVE"
  }
}
```

The payload should contain only the data necessary for the subscribed event.

Sensitive operational information must not be exposed without explicit authorization.

## 7. Delivery Request

Example:

```http
POST /partner/webhooks/events
Content-Type: application/json
X-Webhook-Event-Id: event-123
X-Webhook-Delivery-Id: delivery-456
X-Webhook-Timestamp: 1797338400
X-Webhook-Signature: sha256=<signature>
```

The signature should be computed over a documented canonical representation of the timestamp and raw request body.

The exact signing scheme must be consistent across providers and SDKs.

## 8. Signature Verification

Webhook consumers should:

1. Retrieve the active verification secret.
2. Validate the timestamp.
3. Recompute the signature.
4. Compare signatures using constant-time comparison.
5. Reject invalid signatures.
6. Apply replay protection.
7. Deduplicate previously processed event or delivery identifiers.

Secrets must be rotated through a controlled process.

## 9. Delivery Semantics

The platform should provide at-least-once delivery.

This means:

- A notification may be delivered more than once.
- Delivery order is not guaranteed globally.
- Consumers must deduplicate events.
- Consumers should use event timestamps and resource versions where available.
- Consumers must not assume webhook arrival order represents authoritative resource order.

Webhooks notify consumers about events; they do not replace authoritative resource retrieval.

## 10. Retry Policy

Retry transient failures such as:

- Connection timeouts.
- Network errors.
- HTTP 5xx responses.
- Temporary endpoint unavailability.

Use bounded exponential backoff with jitter.

Permanent failures, invalid endpoint configuration, and exhausted retry policies should be handled according to subscription policy.

Do not retry indefinitely.

## 11. Consumer Response

A successful HTTP acknowledgement indicates that the consumer received the delivery according to the agreed protocol.

It does not prove that the consumer completed its downstream business workflow.

Consumers should acknowledge promptly and process longer-running work asynchronously.

## 12. Duplicate and Out-of-Order Events

Consumers should use:

- Event IDs for deduplication.
- Delivery IDs for delivery-level tracking.
- Resource versions or sequence values where available.
- Authoritative API reads for reconciliation.

A late event must not overwrite newer resource state merely because it arrived later.

## 13. Dead-Letter Handling

After the retry policy is exhausted:

- Record the delivery failure.
- Preserve event and endpoint references.
- Record the final error classification.
- Expose delivery status to authorized operators.
- Support controlled replay where appropriate.

Replay must preserve original event identity and must not be interpreted as a new domain event.

## 14. Endpoint Security

Webhook endpoints must be validated against unsafe destinations.

Controls should include:

- HTTPS requirements.
- URL validation.
- DNS resolution checks.
- Private and reserved address restrictions.
- Redirect restrictions.
- Response size limits.
- Connection and read timeouts.
- Egress network controls.

DNS rebinding and redirect-based SSRF risks must be considered.

## 15. Subscription Management

Partners should be able to:

- Register endpoints.
- Verify endpoint ownership.
- Subscribe to approved event types.
- Rotate signing secrets.
- Pause delivery.
- Resume delivery.
- Inspect delivery status.
- Remove subscriptions.

Subscription changes must be authenticated, authorized, and audited.

## 16. Observability

Track:

- Webhook events published.
- Delivery attempts.
- Successful deliveries.
- Failed deliveries.
- Retry count.
- Dead-letter volume.
- Delivery latency.
- Endpoint availability.
- Signature failures.
- Subscription status.

## 17. Testing

- Signature generation and verification.
- Timestamp validation.
- Replay protection.
- Duplicate event delivery.
- Out-of-order delivery.
- Retry behavior.
- Endpoint timeout tests.
- SSRF protection tests.
- Secret rotation tests.
- Dead-letter replay tests.

## 18. Design Principles

- Delivery is asynchronous.
- At-least-once delivery is expected.
- Consumers deduplicate events.
- Signatures authenticate payload integrity.
- Delivery acknowledgement is not business completion.
- Replay preserves original event identity.
- Webhooks never replace authoritative platform APIs.
