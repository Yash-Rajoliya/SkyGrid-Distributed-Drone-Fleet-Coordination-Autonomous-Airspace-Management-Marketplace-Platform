# Environment Management

## 1. Purpose

Define environment separation and promotion rules from development through production.

## 2. Environment Classes

Typical environments are local development, shared development, automated test, integration, staging and production. Dedicated simulation and hardware-in-the-loop environments may be required.

## 3. Separation

Production must use separate identities, secrets, data boundaries and deployment permissions. Nonproduction environments must not contain unrestricted production credentials or silently connect to live command endpoints.

## 4. Promotion

Promote immutable artifacts between environments. Rebuilds that produce different artifacts should be treated as new candidates rather than assumed equivalent.

Promote versioned configuration separately when it is intentionally environment-specific, with review and audit history.

## 5. Configuration Differences

Document expected differences in capacity, endpoints, integrations and safety restrictions. Avoid environment-specific code paths that are difficult to test or reason about.

## 6. Data Management

Use synthetic or approved anonymized datasets. Control copying and retention of production-derived data. Protect identifiers, location histories, credentials and other sensitive operational information.

## 7. Environment Readiness

Check networking, identity, secret access, database schema, broker topics, observability, quotas and deployment versions. Health checks must verify the dependencies needed for the environment's intended tests.

## 8. Ephemeral Environments

Use isolated ephemeral environments for pull-request and integration testing when feasible. Apply TTLs, quotas and cleanup policies to prevent resource leaks.

## 9. Environment Retirement

Verify that no active workflow or evidence-retention requirement depends on the environment. Revoke credentials and delete resources through the approved process.

## 10. Acceptance

Every environment has a named owner, purpose, access model, data policy, supported workload and documented cleanup or recovery procedure.