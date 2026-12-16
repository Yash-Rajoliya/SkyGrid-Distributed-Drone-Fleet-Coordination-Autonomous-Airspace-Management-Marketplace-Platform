# Logging Strategy

## 1. Purpose

Logging records discrete application and domain events in a structured format so operators can investigate failures, reconstruct workflows, and understand why a service accepted, rejected, or deferred an operation.

## 2. Structured schema

A standard log record should include, where applicable:
- Timestamp in UTC.
- Severity and event name.
- Service name, version, and environment.
- Region and cell.
- Trace, span, request, and correlation identifiers.
- Workflow, mission, event, and command identifiers where relevant.
- Outcome and stable reason code.
- Duration and dependency name.
- Error class and sanitized diagnostic details.

Use stable field names and types. Avoid embedding all context in a single free-text message.

## 3. Event categories

- Application lifecycle and dependency health.
- API requests and authorization outcomes.
- Mission and reservation state transitions.
- Policy and safety evaluation results.
- Command creation, dispatch, acknowledgment, and reconciliation.
- Event processing, retries, and dead-letter handling.
- Security, configuration, and administrative changes.
- Recovery and incident actions.

Important audit events must be persisted through a durable, access-controlled mechanism; ordinary diagnostic logs alone may not satisfy audit requirements.

## 4. Severity

Define consistent meanings for debug, informational, warning, error, and critical events. A warning should represent a condition needing attention or investigation, not merely normal business rejection.

## 5. Privacy and security

Never log credentials, access tokens, private keys, or unrestricted command-signing material. Redact sensitive payloads, minimize personal information, and apply access controls and retention policies.

Treat externally supplied strings as untrusted. Sanitize line breaks and delimiters to prevent log injection.

## 6. Volume control

Use sampling, rate limits, aggregation, and deduplication for repetitive diagnostic events. Do not drop mandatory audit records because diagnostic logging is noisy.

## 7. Acceptance criteria

Logs are structured, correlated, redacted, searchable, and subject to defined retention and access policies. High-severity events identify an actionable reason and relevant operational context.
