
# Error Model

## 1. Overview

The Error Model defines a consistent way to represent, classify, and communicate failures across platform APIs.

A standardized error contract improves client behavior, troubleshooting, observability, and integration reliability.

Errors must distinguish request failures from accepted asynchronous operations and uncertain downstream execution outcomes.

## 2. Objectives

- Standardize error responses.
- Provide machine-readable error codes.
- Avoid leaking sensitive implementation details.
- Support actionable client recovery.
- Correlate errors across services.
- Distinguish retryable and non-retryable failures.
- Preserve uncertain operation outcomes.

## 3. Standard REST Error Structure

Example:

```json
{
  "type": "https://api.example.com/problems/validation-error",
  "title": "Request validation failed",
  "status": 400,
  "code": "REQUEST_VALIDATION_FAILED",
  "detail": "One or more request fields are invalid.",
  "instance": "/api/v1/missions",
  "traceId": "trace-123",
  "correlationId": "corr-456",
  "errors": [
    {
      "field": "destination",
      "code": "INVALID_COORDINATE",
      "message": "Destination coordinates are invalid."
    }
  ]
}
```

The structure follows the general Problem Details approach, with platform-specific extension fields.

## 4. Standard Fields

| Field | Description |
|---|---|
| type | URI identifying the error category. |
| title | Short human-readable summary. |
| status | HTTP status code. |
| code | Stable machine-readable error code. |
| detail | Safe explanatory information. |
| instance | Request or resource reference. |
| traceId | Distributed tracing identifier. |
| correlationId | Cross-service workflow correlation. |
| errors | Optional field-level validation details. |

Sensitive internal stack traces, credentials, and infrastructure details must never be exposed in client responses.

## 5. Error Categories

| Category | Example |
|---|---|
| Validation | Invalid coordinates or malformed input. |
| Authentication | Missing or invalid credentials. |
| Authorization | Caller lacks required permission. |
| Not Found | Resource does not exist or is inaccessible. |
| Conflict | Invalid state transition or duplicate operation. |
| Rate Limited | Request quota exceeded. |
| Dependency Failure | Required upstream service unavailable. |
| Timeout | Operation exceeded its deadline. |
| Internal Failure | Unexpected service error. |
| Safety Rejection | Requested action failed a safety constraint. |
| Indeterminate Outcome | Execution status cannot yet be established. |

## 6. HTTP Status Conventions

| Status | Usage |
|---|---|
| 200 | Successful request. |
| 201 | Resource created. |
| 202 | Request accepted for asynchronous processing. |
| 204 | Successful operation with no response body. |
| 400 | Malformed or invalid request. |
| 401 | Authentication required or invalid. |
| 403 | Authenticated caller lacks permission. |
| 404 | Resource unavailable or not found. |
| 409 | State or idempotency conflict. |
| 412 | Conditional request precondition failed. |
| 422 | Semantically invalid request. |
| 429 | Rate limit exceeded. |
| 500 | Unexpected internal failure. |
| 502 | Invalid upstream response. |
| 503 | Service unavailable. |
| 504 | Upstream timeout. |

Status selection must reflect the actual failure semantics.

## 7. Retryability

Errors should be classified as:

- Non-retryable.
- Retryable after backoff.
- Retryable after client correction.
- Requires reconciliation.
- Requires human intervention.

Clients must not retry every failure indiscriminately.

Mutating requests must use idempotency controls before retries.

## 8. Asynchronous Operations

A `202 Accepted` response means the request was accepted for processing, not that the workflow completed.

The response should provide an operation or resource reference and a documented status retrieval mechanism.

## 9. Indeterminate Outcomes

An API timeout does not necessarily mean the requested operation failed.

For operations affecting physical execution:

- Preserve the operation identity.
- Reconcile against authoritative state.
- Inspect command and device acknowledgements.
- Avoid blindly resubmitting physical commands.
- Report an explicit pending or indeterminate state when necessary.

## 10. Error Mapping

Internal service errors should be mapped to stable public error codes.

Implementation-specific database, network, and framework errors should not leak through the public API.

## 11. Observability

Track:

- Error count by code.
- Error rate by endpoint.
- Status code distribution.
- Retry frequency.
- Timeout frequency.
- Indeterminate operation count.
- Upstream dependency failures.

## 12. Testing

- Error schema validation.
- Status mapping tests.
- Sensitive-data redaction tests.
- Retry classification tests.
- Timeout behavior tests.
- Asynchronous operation tests.
- Error correlation tests.

## 13. Design Principles

- Error codes are stable contracts.
- Error details are safe and actionable.
- Retryability is explicit.
- Accepted is not completed.
- Timeouts do not prove failure.
- Physical actions require reconciliation before resubmission.
