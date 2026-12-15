# Contract Testing

## 1. Purpose

Prevent incompatible changes between API consumers, service providers, Kafka producers and consumers.

## 2. Contract Types

- HTTP and RPC request/response contracts.
- Event envelope and schema contracts.
- Protobuf service and message contracts.
- Authentication and authorization error contracts.
- State-machine and operation-status contracts.
- Telemetry units, timestamps and sequence semantics.

## 3. Compatibility Rules

Define compatibility by protocol and consumer expectations. Adding an optional field may be compatible, while changing units, enum meaning, required fields or ordering semantics may be breaking even when the schema compiles.

Schema compatibility does not automatically imply behavioral compatibility.

## 4. Event Envelope

Where applicable, contracts should define event ID, event type, schema version, tenant/region scope, entity key, event time, production time, sequence/version metadata, correlation ID and trace context.

Sensitive payloads must be minimized and access-controlled.

## 5. Provider and Consumer Tests

Consumers publish their assumptions as executable tests. Providers verify those assumptions against their implementation. Include negative tests for malformed, unsupported and unauthorized requests.

## 6. Evolution

Use explicit schema versions and reviewed migration plans. Test old and new producers/consumers during rolling deployment. Define the compatibility window and removal criteria for deprecated fields.

## 7. Safety-Sensitive Contracts

Commands and safety decisions require precise semantics for expiry, authorization, sequence, outcome and error status. Do not reuse a generic success response to represent both acceptance and physical execution.

## 8. CI Enforcement

Run contract verification before merging or releasing changes that affect shared interfaces. Store the tested schema and producer/consumer revisions with the result.