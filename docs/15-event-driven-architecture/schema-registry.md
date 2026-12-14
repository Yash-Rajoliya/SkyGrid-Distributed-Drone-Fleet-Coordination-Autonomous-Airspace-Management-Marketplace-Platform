# Schema Registry

## 1. Purpose

The schema registry stores and distributes versioned event schemas and compatibility metadata. It provides a controlled contract boundary between independently deployed producers and consumers.

The implementation may use a compatible schema-registry product; the platform contract does not depend on one vendor-specific API.

## 2. Responsibilities

The registry or associated governance tooling must:

- Assign stable schema identifiers.
- Store immutable schema versions.
- Associate schemas with event types and subjects.
- Enforce configured compatibility rules.
- Validate proposed schema changes in CI.
- Restrict schema registration and compatibility-policy changes.
- Expose approved schemas to producers, consumers, and tooling.
- Retain enough metadata for audit and replay.
- Support controlled deprecation and migration.

## 3. Schema format

The platform may use Avro, Protobuf, or JSON Schema according to domain needs. A topic or contract family should have a clearly documented format and compatibility policy.

Use a small number of governed formats rather than allowing every service to invent its own serialization conventions.

## 4. Registration lifecycle

1. Author defines a schema change and updates its contract documentation.
2. CI performs syntax, lint, compatibility, and policy checks.
3. Domain owner reviews semantic meaning and consumer impact.
4. Security and privacy review is required when classification or exposure changes.
5. An authorized process registers the approved schema.
6. Producer and consumer artifacts are generated or validated against the registered contract.
7. Deployment proceeds under the documented rollout strategy.

Production services should not register arbitrary schemas as a side effect of ordinary event publication.

## 5. Subject and ownership model

The subject strategy must be explicit. Options include event-type subjects, topic-based subjects, or record-name subjects. The selected strategy must support independent evolution without creating accidental compatibility coupling between unrelated events.

Each subject has:

- A domain owner.
- A serialization format.
- A compatibility mode.
- A current approved version.
- A deprecation policy.
- CI enforcement.

## 6. Compatibility policy

Compatibility is chosen per contract based on deployment order and consumer requirements.

- **Backward compatibility:** New schema can be read by consumers built for the previous schema, under the selected format's semantics.
- **Forward compatibility:** Older schema can be read by consumers built for the newer schema, under the selected format's semantics.
- **Full compatibility:** Both directions are supported.
- **Breaking change:** Requires an explicit migration, often a new event version or subject.

Compatibility must be tested using the actual registry and serialization format. Field names alone do not prove semantic compatibility.

## 7. Availability and caching

Producers and consumers should cache approved schema metadata and avoid making every event dependent on a synchronous registry lookup. Cache invalidation and schema availability behavior must be tested.

Unknown schema identifiers must not be interpreted as a valid empty payload. Depending on event criticality, the consumer should pause or quarantine the affected partition/message, route it to a controlled failure path, and alert the owner.

## 8. Security

Only authorized identities may register or modify schemas. Consumers should retrieve schemas from approved registry endpoints. Registry administration must be separated from normal service runtime permissions.

## 9. Disaster recovery

Schema IDs and compatibility metadata must remain resolvable for retained events. Recovery procedures must restore registry metadata consistently with retained Kafka data and archived records.

## 10. Acceptance criteria

The registry is operationally ready when schema ownership, compatibility policy, registration permissions, backup and recovery, cache behavior, CI enforcement, and incident handling are tested and documented.