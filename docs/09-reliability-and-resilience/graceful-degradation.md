# Graceful Degradation

## 1. Purpose

Graceful degradation preserves safe, useful functionality when nonessential components or capabilities are unavailable.

Degradation must be explicit, observable, and governed by approved policy. It must not silently remove a mandatory safety check.

## 2. Degradation levels

Possible service states include:
- `NORMAL`
- `DEGRADED`
- `RESTRICTED`
- `READ_ONLY`
- `RECOVERY_REQUIRED`
- `UNAVAILABLE`

The exact state model is service-specific. A regional operational state may be more restrictive than a service's process health state.

## 3. Examples

| Failure | Potential permitted behavior | Required boundary |
|---|---|---|
| AI recommendation unavailable | Use an approved deterministic or human-assisted alternative | Do not relax safety constraints |
| Analytics unavailable | Continue operational workflows without analytical dashboards | Do not use stale analytics as authoritative state |
| Notification provider unavailable | Persist notification intent and retry within policy | Do not lose critical audit records |
| Redis unavailable | Use a controlled authoritative-read path or reject affected operations | Do not assume cached ownership is valid |
| Kafka lag elevated | Apply backpressure and prioritize critical topics according to policy | Do not allow unbounded queue growth |
| Global control plane unavailable | Continue only pre-authorized regional functions | Enforce configuration validity and regional authority |
| Safety evidence unavailable | Pause, reject, or escalate affected actions | Never fail open |

## 4. Degradation decision

1. Identify the unavailable capability.
2. Determine whether it is mandatory for the requested action.
3. Select an approved degraded mode.
4. Enforce the mode at the service boundary.
5. Publish health and operational status.
6. Record affected operations and rejected actions.
7. Restore normal mode only after dependency health and correctness checks pass.

## 5. Recovery from degradation

Restoring a dependency does not automatically justify restoring traffic. Revalidate cached state, queued work, schema compatibility, consumer offsets, and ownership before returning to normal operation.

## 6. Acceptance criteria

- Degraded modes are documented and testable.
- Critical controls remain enforced.
- Rejected or deferred work has explicit outcomes.
- State restoration includes reconciliation where necessary.
- Operators can determine which functions remain available.
