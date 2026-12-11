
# Configuration Catalog

## 1. Purpose

This catalog defines configuration categories, ownership, and governance rules. Exact variable names should be recorded when the relevant service implementation is introduced.

Configuration must be explicit, validated at startup or update time, and separated from secrets and authoritative business state.

## 2. Configuration categories

| Category | Examples | Owner | Required controls |
|---|---|---|---|
| Service runtime | Port, worker count, graceful-shutdown timeout | Service owner | Typed validation, safe defaults |
| Database connectivity | Endpoint, pool size, connection timeout | Service/platform owner | Secret references, least privilege, timeout bounds |
| Kafka connectivity | Bootstrap endpoints, consumer group, topic mapping | Service/platform owner | Authentication, schema validation, lag monitoring |
| Redis | Endpoint, TTL policy, pool settings | Service owner | Explicit ephemeral-state semantics, failover policy |
| Object storage | Bucket reference, prefix, encryption and retention settings | Data/platform owner | IAM restrictions, lifecycle rules, access logging |
| API limits | Request quotas, body limits, concurrency limits | API/service owner | Abuse protection, observable rejections |
| Retry behavior | Attempt limits, backoff, retryable error classes | Service owner | Bounded retries and idempotency |
| Timeout policy | Request, dependency, workflow, and shutdown timeouts | Service owner | Consistent deadline propagation |
| Feature flags | Controlled rollout switches | Feature owner | Authorization, audit, expiry/review |
| Autonomy policy | Permitted modes and operating constraints | Autonomy/safety owner | Versioning, approvals, audit, rollback |
| Safety rules | Applicable thresholds and mandatory constraints | Safety owner | Change control, validation, test coverage |
| Command security | Signing key reference, expiry limits, sequence policy | Security/command owner | Managed keys, rotation, access audit |
| Telemetry | Sampling, batch sizes, ingestion limits | Telemetry owner | Bounded memory, overload behavior |
| Observability | Export endpoints, sampling, log levels | Platform/service owner | Redaction, cardinality and cost controls |
| Regional routing | Region/cell identity, routing policy | Platform owner | Explicit ownership, reviewed changes |
| Retention | Audit, telemetry, event, and object retention | Data governance owner | Legal and contractual review |

## 3. Configuration sources

Use a controlled precedence model, for example:

1. Validated application defaults.
2. Environment-specific non-secret configuration.
3. Approved runtime configuration.
4. Secret references from an approved secrets manager.

The exact precedence must be defined by the implementation. Avoid ambiguous overrides where operators cannot determine the effective value.

## 4. Secret handling

Passwords, API tokens, private keys, signing material, and sensitive provider credentials must not be stored in source code, committed `.env` files, container images, or logs.

Use a secrets manager or approved secret-injection mechanism. Access must be scoped, auditable, and revocable. Rotation must be tested, including behavior during partial rotation and provider failure.

`.env.example` files may contain safe placeholder values and documentation, never live credentials.

## 5. Validation and safety

Configuration must be validated for type, range, allowed values, dependencies, and compatibility before use. Invalid configuration should cause a clear startup failure or a controlled rejection of the update rather than silent coercion.

Safety-sensitive policy updates require an approved version, effective time, audit record, and rollback plan. If the active policy is missing or invalid, the affected operation must follow its defined safe behavior; it must not assume permissive defaults.

## 6. Runtime changes

Runtime configuration changes must define:
- Who may change the value.
- Whether approval is required.
- How the change is versioned and audited.
- Which services receive the update.
- How partial propagation is detected.
- How rollback works.
- Whether existing workflows retain their original policy version or adopt the new version.

## 7. Configuration observability

Expose effective non-secret configuration metadata where operationally useful, including version and source. Never expose secret values. Alert on invalid configuration, stale policy distribution, failed rotation, and inconsistent configuration across regional cells.

## 8. Catalog maintenance

Add configuration entries as actual configuration contracts are introduced. Record exact key names, types, defaults, ranges, owners, and security classifications in service-level configuration documentation.
