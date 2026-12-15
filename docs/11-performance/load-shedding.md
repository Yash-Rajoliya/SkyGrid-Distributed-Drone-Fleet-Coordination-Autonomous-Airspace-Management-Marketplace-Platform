# Load Shedding

## 1. Purpose

Prevent overload cascades by rejecting or deferring work that cannot be processed safely within available capacity.

## 2. Admission Control

Apply bounded admission at gateways, service queues, optimization schedulers and event-processing boundaries. Limits should account for tenant fairness, workload priority, queue age and downstream saturation.

## 3. Workload Priority

Define priorities through approved policy. Potential classes include safety and command control, mission state transitions, essential telemetry, ordinary user requests, optimization, analytics and background replay.

Priority must not bypass authentication, authorization, safety validation or audit requirements.

## 4. Shedding Actions

Possible actions include:

- Reject new low-priority requests.
- Reduce optional enrichment.
- Defer nonurgent optimization.
- Pause nonessential replay.
- Reduce analytics refresh frequency.
- Apply per-tenant concurrency limits.
- Return explicit retry-after guidance for retry-safe operations.
- Stop accepting payloads that exceed defined limits.

## 5. Queue Policy

Queues must be bounded by count, bytes or both. Apply expiry and dead-letter handling where appropriate. Old telemetry may still have historical value but may no longer be suitable for live hot-state updates; preserve the distinction.

## 6. Safety-Critical Behavior

Do not silently drop required command receipts, safety-relevant events or audit evidence. If the system cannot process required safety inputs within policy, mark state unknown/degraded and follow the approved operational response.

Never turn a failed safety check into approval because the system is overloaded.

## 7. Recovery

Use gradual recovery, queue-drain limits and hysteresis. Restore optional workloads in stages to avoid repeated overload. Confirm downstream capacity before resuming replay or bulk jobs.

## 8. Observability

Record shed requests, reason, workload class, tenant, queue age, overload duration and recovery time without using unbounded identifiers as metric labels.

## 9. Testing

Simulate sudden bursts, downstream slowdown, retry storms and regional capacity loss. Verify bounded memory, predictable rejection, continued critical controls and stable recovery.