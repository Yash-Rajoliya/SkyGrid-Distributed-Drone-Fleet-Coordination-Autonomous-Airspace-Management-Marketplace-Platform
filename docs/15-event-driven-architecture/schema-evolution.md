# Schema Evolution

## 1. Purpose

Schema evolution allows event producers and consumers to change independently without silently corrupting event meaning or making retained history unreadable.

Compatibility is both structural and semantic. A schema may pass a structural compatibility check while changing the meaning, units, or interpretation of an existing field.

## 2. Rules for additive changes

Additive changes may be compatible when the chosen schema format and compatibility policy support them. Examples include adding an optional field with a well-defined default or adding a new enum value when all consumers safely handle unknown values.

Before an additive change:

1. Identify all consumers and their deployment cadence.
2. Validate registry compatibility.
3. Define default and absent-field behavior.
4. Confirm payload size and performance impact.
5. Update examples, tests, and the event catalog.
6. Roll out consumers and producers in a safe order.

## 3. Breaking changes

Potentially breaking changes include:

- Removing or renaming fields.
- Changing a field's type or units.
- Reinterpreting an existing enum value.
- Changing identifier semantics.
- Changing timestamp meaning.
- Altering whether a field is required.
- Changing partition keys or ordering assumptions.
- Changing the meaning of an event without changing its name.

A breaking semantic change must not be disguised as an additive schema update.

## 4. Migration strategies

Choose a migration strategy based on risk and consumer capability:

- Add a new optional field and migrate consumers gradually.
- Introduce a new event version or subject.
- Publish old and new contracts temporarily where duplication is safe and explicitly governed.
- Use a versioned transformation for historical data where required.
- Stop publication of an old contract only after consumer migration is verified.

Dual-publishing requires explicit idempotency and reconciliation design. It must not cause a payment, mission transition, or physical action to occur twice.

## 5. Producer and consumer rollout

A common safe sequence is:

1. Register a compatible schema.
2. Deploy consumers that can handle both old and new forms.
3. Deploy producers that emit the new compatible form.
4. Observe processing, errors, and business-level correctness.
5. Remove obsolete behavior only after the agreed migration condition is met.

The sequence may differ for the selected serialization format or deployment topology. The migration plan must state the correct order rather than blindly applying this template.

## 6. Historical data and replay

Retained events may outlive multiple software versions. Replay tooling must resolve the original schema and either:

- Decode with the historical schema and transform to a supported internal representation; or
- Use a reviewed compatibility path that preserves original semantics.

Do not reinterpret old payloads using a new schema merely because the event name is unchanged.

## 7. Contract testing

Tests must cover:

- Schema parsing and serialization.
- Registry compatibility.
- Old producer to new consumer behavior.
- New producer to old consumer behavior where required.
- Unknown enum and optional-field handling.
- Semantic invariants, units, timestamps, and version behavior.
- Replay of representative historical records.

## 8. Ownership and deprecation

The event owner approves semantic changes and documents migration. Consumers are responsible for reporting compatibility gaps. Deprecated schemas remain available for as long as retained data or supported consumers require them, subject to approved retention and governance policies.

## 9. Safety-sensitive event changes

Changes involving airspace restrictions, safety decisions, drone readiness, command outcomes, or mission state require explicit safety and domain review. Missing or unknown critical data must not default to approval.

## 10. Completion criteria

A schema change is complete when compatibility is verified, consumers are migrated, monitoring is clean, documentation is updated, and rollback or forward-recovery behavior is documented.