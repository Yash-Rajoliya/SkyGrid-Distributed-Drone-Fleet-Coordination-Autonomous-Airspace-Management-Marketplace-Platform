
# gRPC API Conventions

## 1. Overview

gRPC is the preferred synchronous communication mechanism for many internal service-to-service interactions.

It provides strongly typed service contracts using Protocol Buffers and supports unary, server-streaming, client-streaming, and bidirectional-streaming communication.

## 2. Objectives

- Standardize internal service contracts.
- Provide efficient typed communication.
- Support explicit deadlines.
- Enable controlled schema evolution.
- Improve service interoperability.
- Support regional service boundaries.
- Provide consistent error and metadata handling.

## 3. Service Definition

Define services using Protocol Buffers.

Example:

```protobuf
syntax = "proto3";

package platform.mission.v1;

service MissionService {
  rpc GetMission(GetMissionRequest)
      returns (GetMissionResponse);

  rpc CreateMission(CreateMissionRequest)
      returns (CreateMissionResponse);

  rpc CancelMission(CancelMissionRequest)
      returns (CancelMissionResponse);
}

message GetMissionRequest {
  string mission_id = 1;
}

message GetMissionResponse {
  string mission_id = 1;
  string status = 2;
  string region_id = 3;
}
```

This is an illustrative contract, not a complete production schema.

## 4. Naming Conventions

- Use lowercase package names.
- Include a version in the package namespace.
- Use PascalCase for message and service names.
- Use snake_case for field names.
- Use descriptive RPC names.
- Preserve field numbers after publication.

Example package:

`platform.airspace.v1`

## 5. RPC Design

Use unary RPCs for normal request-response operations.

Use streaming only when the interaction requires continuous or incremental data transfer.

Long-lived streams must define:

- Authentication behavior.
- Resource limits.
- Heartbeat strategy.
- Cancellation behavior.
- Reconnection semantics.
- Backpressure handling.
- Maximum message size.

## 6. Deadlines and Cancellation

Every RPC should have an explicit deadline appropriate to its operation.

Clients should propagate cancellation when the caller no longer needs the result.

A timeout does not prove that a mutating operation was not processed.

Mutating RPCs should use idempotency or operation identifiers and support reconciliation where necessary.

## 7. Metadata

Approved metadata may include:

- Correlation ID.
- Trace context.
- Authenticated identity.
- Tenant context.
- Region context.
- Request deadline.
- Idempotency key.

Sensitive credentials must not be written into application logs or tracing attributes.

## 8. Error Handling

Use standard gRPC status codes.

| Code | Typical Meaning |
|---|---|
| INVALID_ARGUMENT | Invalid request. |
| UNAUTHENTICATED | Caller identity is invalid or missing. |
| PERMISSION_DENIED | Caller lacks required permission. |
| NOT_FOUND | Resource not found or inaccessible. |
| ALREADY_EXISTS | Duplicate resource or operation. |
| FAILED_PRECONDITION | Required state or condition not satisfied. |
| ABORTED | Concurrency or transaction conflict. |
| RESOURCE_EXHAUSTED | Quota or capacity exceeded. |
| DEADLINE_EXCEEDED | RPC deadline exceeded. |
| UNAVAILABLE | Service unavailable. |
| INTERNAL | Unexpected internal failure. |

Error details should use stable, documented application error identifiers.

## 9. Protocol Buffers Compatibility

- Never reuse deleted field numbers.
- Reserve removed field numbers and names.
- Avoid changing existing field types incompatibly.
- Do not change the meaning of existing fields.
- Prefer adding optional fields.
- Validate schema changes in CI.
- Maintain compatibility across supported service versions.

## 10. Security

Internal gRPC communication must enforce:

- Workload identity.
- TLS or mutual TLS as required.
- Service-level authorization.
- Tenant and region validation.
- Message size limits.
- Request quotas.
- Audit for sensitive operations.

## 11. Reliability

Implement:

- Explicit deadlines.
- Bounded retries.
- Exponential backoff with jitter.
- Circuit breakers.
- Connection health checks.
- Load shedding.
- Backpressure.

Retries must be limited to operations with safe retry semantics.

## 12. Observability

Track:

- RPC count.
- RPC latency.
- Status code distribution.
- Deadline exceeded count.
- Connection failures.
- Message sizes.
- Streaming connection duration.
- Service dependency health.

## 13. Testing

- Protobuf compatibility tests.
- RPC contract tests.
- Authentication and authorization tests.
- Deadline and cancellation tests.
- Retry behavior tests.
- Streaming tests.
- Load tests.
- Failure injection tests.

## 14. Design Principles

- Contracts are explicit and versioned.
- Deadlines are mandatory.
- Retries are semantics-aware.
- Field numbers are permanent.
- Internal calls are authenticated.
- Service ownership remains explicit.
