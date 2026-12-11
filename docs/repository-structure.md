
# Repository Structure

## 1. Purpose

This document defines the intended repository organization for the Drone Fleet Coordination & Airspace Marketplace. The documentation structure is authoritative for documentation paths; implementation directories may evolve as services are introduced.

## 2. Repository organization principles

- Organize code by deployable service or independently owned platform capability.
- Keep domain contracts separate from implementation details.
- Keep reusable libraries small and avoid hidden cross-service coupling.
- Separate deployment configuration from application source.
- Keep security policies, schemas, migrations, tests, and operational artifacts version-controlled.
- Do not commit credentials, private keys, production telemetry, or sensitive operational data.
- Keep generated code distinguishable from source contracts.
- Require owners and validation rules for shared contracts.

## 3. Intended top-level layout

```text
drone-fleet-coordination-platform/
├── README.md
├── LICENSE
├── CONTRIBUTING.md
├── CODE_OF_CONDUCT.md
├── SECURITY.md
├── CHANGELOG.md
├── Makefile
├── .editorconfig
├── .gitignore
├── .dockerignore
├── .env.example
├── docs/
├── apps/
│   ├── operator-console/
│   └── fleet-management-web/
├── services/
│   ├── identity/
│   ├── api-gateway/
│   ├── fleet/
│   ├── pilot/
│   ├── airspace/
│   ├── marketplace/
│   ├── mission-orchestrator/
│   ├── planning-engine/
│   ├── conflict-engine/
│   ├── safety-engine/
│   ├── command-service/
│   ├── telemetry-gateway/
│   ├── telemetry-processor/
│   ├── notification/
│   └── audit/
├── ai/
│   ├── autonomy-policy/
│   ├── route-optimization/
│   ├── fleet-optimization/
│   └── evaluation/
├── contracts/
│   ├── openapi/
│   ├── protobuf/
│   ├── events/
│   └── schemas/
├── shared/
│   ├── go/
│   ├── python/
│   └── typescript/
├── migrations/
│   ├── postgresql/
│   └── postgis/
├── infrastructure/
│   ├── terraform/
│   ├── kubernetes/
│   ├── helm/
│   └── networking/
├── deploy/
│   ├── local/
│   ├── development/
│   ├── staging/
│   └── production/
├── tests/
│   ├── contract/
│   ├── integration/
│   ├── end-to-end/
│   ├── simulation/
│   ├── performance/
│   ├── security/
│   └── safety/
├── tools/
├── scripts/
└── .github/
    ├── workflows/
    ├── ISSUE_TEMPLATE/
    └── PULL_REQUEST_TEMPLATE.md
```

This is an intended target layout, not a statement that all directories or services already exist. A directory should be created when it has an owner and a concrete implementation or contract responsibility.

## 4. Service directory convention

A typical Go service may use:

```text
services/example-service/
├── cmd/
│   └── example-service/
│       └── main.go
├── internal/
│   ├── api/
│   ├── application/
│   ├── domain/
│   ├── infrastructure/
│   └── observability/
├── migrations/
├── config/
├── tests/
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

A Python AI or optimization service may use:

```text
ai/example-service/
├── src/
│   └── example_service/
│       ├── __init__.py
│       ├── api/
│       ├── application/
│       ├── domain/
│       ├── models/
│       └── observability/
├── tests/
├── pyproject.toml
├── Dockerfile
└── README.md
```

These layouts are conventions. They should be adapted to the chosen frameworks without introducing unnecessary abstraction.

## 5. Contracts and generated artifacts

- OpenAPI specifications describe REST interfaces.
- Protobuf files describe applicable gRPC interfaces.
- Event schemas describe published and consumed messages.
- Database migrations describe schema evolution.
- Generated clients and code must identify their source contract and generation process.
- Backward-incompatible changes require explicit versioning or a coordinated migration plan.

## 6. Testing placement

Tests should be located close to the component where useful and also grouped by system-level concern where necessary. Safety, simulation, performance, and contract tests must be discoverable independently of unit tests.

## 7. Documentation ownership

The `docs/` directory contains the architecture and operational reference. Service-specific README files should explain how to build, run, test, configure, and operate the service, and should link to the canonical domain and architecture documents instead of duplicating them.

## 8. Repository evolution

Changes to top-level structure require review for build-system impact, ownership, code generation, CI, and developer onboarding. Do not split into separate repositories merely to mirror organizational boundaries before the ownership and release model justifies it.
