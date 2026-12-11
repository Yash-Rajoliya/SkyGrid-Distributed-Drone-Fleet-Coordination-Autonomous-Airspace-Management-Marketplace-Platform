# Split-Brain Prevention

## 1. Purpose

Split brain occurs when multiple workers or regions believe they are the authoritative writer for the same protected resource.

## 2. Prevention Mechanisms

- One authoritative ownership record.
- Monotonic fencing epochs.
- Conditional writes or compare-and-set updates.
- Current-owner validation at command boundaries.
- Consensus-backed coordination where leader election is required.
- Controlled routing and ownership transfers.
- No promotion during unresolved authority ambiguity.

## 3. Why Leases Alone Are Insufficient

An old worker may pause, lose connectivity, and resume after its lease has expired. Without fencing, it may continue writing or issuing commands. A monotonically increasing epoch lets downstream authorities reject stale owners.

## 4. Failover Protocol

1. Detect loss of the current owner.
2. Determine whether the authoritative coordination mechanism can safely grant a new epoch.
3. Fence the previous owner.
4. Restore and validate the new owner's state.
5. Reconcile in-flight operations.
6. Resume eligible writes and commands.

If fencing cannot be established, do not permit competing authoritative writers.

## 5. Data Replication

Asynchronous replicas may lag. Promotion must consider the accepted data-loss envelope, ownership state, and reconciliation requirements. Never infer that a replica is current solely because it is reachable.

## 6. Testing

Simulate delayed workers, asymmetric network partitions, expired leases, stale routing caches, delayed messages, and old owners returning after recovery.

## 7. Related Documents

- `leases.md`
- `mission-ownership.md`
- `shard-ownership.md`
- `regional-leader-election.md`