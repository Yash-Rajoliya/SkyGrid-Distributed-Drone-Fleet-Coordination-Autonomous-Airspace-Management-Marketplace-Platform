# Leases

## 1. Purpose

A lease grants time-bounded ownership of a resource or workflow. Leases help coordinate work but do not, by themselves, prevent an expired owner from continuing after a pause or network partition.

## 2. Lease Record

A lease should include:
- Resource and ownership scope.
- Owner identity.
- Expiry according to the lease authority's clock.
- Monotonic fencing epoch or token.
- Renewal and acquisition metadata.
- State/version needed for compare-and-set operations.

## 3. Acquisition and Renewal

Acquire leases through an authoritative mechanism with atomic ownership checks. Renew before expiry with bounded jitter. If renewal fails or ownership cannot be verified, the worker must stop initiating protected writes and commands.

## 4. Fencing

Each ownership change advances the fencing epoch. Every protected write or command boundary validates that the supplied epoch is current. A stale owner with an old token must be rejected even if it still believes its lease is valid.

## 5. Clock and Network Considerations

Do not rely solely on worker-local clocks to establish ownership. Lease expiry is interpreted by the authoritative lease mechanism. Network delay and process pauses must be assumed.

## 6. Failure Handling

If the lease authority is unavailable, workers must not independently elect themselves as valid owners for safety-critical work. Follow the defined degraded mode and reconciliation process.

## 7. Related Documents

- `mission-ownership.md`
- `shard-ownership.md`
- `distributed-locking.md`
- `../03-data/data-locality.md`