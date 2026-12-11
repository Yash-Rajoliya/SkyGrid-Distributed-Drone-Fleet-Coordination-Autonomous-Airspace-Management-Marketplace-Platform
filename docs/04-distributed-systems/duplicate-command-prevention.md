# Duplicate Command Prevention

## 1. Purpose

Duplicate command prevention protects against repeated physical actions caused by retries, message redelivery, reconnection, failover, or uncertain acknowledgements.

## 2. Required Identifiers

Each command has a stable command ID and a sequence number within its declared scope. The envelope also identifies the target, mission or control session, ownership epoch, expiry, and authorization reference.

## 3. Deduplication Boundary

Deduplication must occur at the strongest available command-acceptance boundary, ideally including the gateway or drone protocol. A platform-side record alone cannot guarantee that a remote device will never repeat an action if the device lacks persistent deduplication support.

## 4. Processing Rules

- Same ID and same payload: return the known disposition or safely suppress duplicate execution.
- Same ID and conflicting payload: reject and raise a security or integrity signal.
- Lower or stale sequence: reject unless a formally defined protocol exception applies.
- Expired command: reject.
- Stale ownership epoch: reject.
- Unknown prior outcome: reconcile before creating a new physical action.

## 5. Reconnection and Failover

After reconnect, exchange supported sequence and status evidence. Do not resend every pending command indiscriminately. Classify each command as confirmed, expired, superseded, or outcome-unknown.

## 6. Limitations

Exactly-once physical execution cannot be promised unless the device and transport protocol provide the necessary durable identity and execution semantics. Where that is unavailable, the platform must expose uncertainty and use reconciliation.

## 7. Related Documents

- `idempotency.md`
- `command-ordering.md`
- `command-sequencing.md`
- `state-reconciliation.md`