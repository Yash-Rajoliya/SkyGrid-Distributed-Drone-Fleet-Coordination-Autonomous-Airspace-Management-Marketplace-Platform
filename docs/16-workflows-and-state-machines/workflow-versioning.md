# Workflow Versioning

## 1. Purpose

Workflow versioning allows definitions and activity behavior to evolve while existing workflow instances may remain active for extended periods.

A deployment must not silently reinterpret the state or history of a running workflow.

## 2. Versioned artifacts

Track versions for:

- Workflow definitions.
- Activity contracts.
- Domain state-machine definitions.
- Event schemas used by the workflow.
- Policy references and decision inputs.
- Serialization formats for persisted workflow data.

Not every artifact uses the same version scheme. The relationship among versions must be documented.

## 3. Change classification

- **Compatible change:** Preserves existing workflow history semantics and state progression.
- **Versioned branch:** New instances use a new definition while existing instances continue under the prior version.
- **Migration:** An explicit transformation changes persisted workflow state or definition binding.
- **Breaking change:** Requires controlled migration, completion of old instances, or another reviewed compatibility strategy.

## 4. Safe rollout

1. Classify the change and identify active workflows.
2. Test old histories against the new engine and deployment.
3. Define which versions new instances use.
4. Verify activity and event compatibility.
5. Deploy the engine and definition in a compatible sequence.
6. Monitor version-specific failures and stuck workflows.
7. Migrate instances only through a supported, audited mechanism.

## 5. Persisted state compatibility

State names and history events are part of the recovery contract. Renaming a state or changing the meaning of a historical step may break replay or deterministic workflow reconstruction.

Prefer additive transitions or explicit migration functions. Never change the meaning of an existing history event silently.

## 6. Safety and policy changes

A running workflow may have been created under an older business policy, but current physical command execution must follow the applicable current authorization and safety rules. Historical policy versions remain evidence of prior decisions; they are not automatic current approval.

## 7. Rollback

Rollback must consider already-started workflow instances, completed external effects, and persisted histories. Reverting application code does not reverse payment, reservation, notification, or physical effects.

If forward recovery is safer than rollback, use a documented forward-fix and reconciliation path.

## 8. Testing

Test old-version recovery, mixed-version workers, migration failures, timer restoration, state-name changes, and workflows spanning deployments.