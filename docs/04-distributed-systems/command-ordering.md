# Command Ordering

## 1. Purpose

Command ordering prevents incompatible or stale actions from being accepted in an unintended order for a drone, mission, or control authority.

## 2. Ordering Scope

Ordering must be explicitly defined, for example:
- Per drone command stream.
- Per mission.
- Per control session.
- Per emergency-action channel.

A platform-wide total order is neither assumed nor generally required.

## 3. Sequence Validation

Each command includes a stable ID, target, scope, sequence, expiry, mission/assignment reference, ownership epoch, and authorization evidence. The accepting boundary validates that the sequence is expected and that the command has not expired or been superseded.

## 4. Concurrency

Allocate sequence numbers through an authoritative mechanism. Concurrent writers must not independently issue conflicting sequences. A new owner receives a new ownership epoch and reconciles the last accepted sequence before resuming.

## 5. Emergency Preemption

Emergency actions use a dedicated, explicitly specified priority and authorization path. They may supersede ordinary queued actions only according to deterministic safety policy. Preemption must invalidate or fence incompatible pending commands and be auditable.

## 6. Reordering and Retries

A delayed command with a lower sequence must not override a newer accepted command. Duplicate delivery of the same command ID should return the recorded disposition where supported.

## 7. Related Documents

- `command-sequencing.md`
- `duplicate-command-prevention.md`
- `../03-data/telemetry-data-model.md`