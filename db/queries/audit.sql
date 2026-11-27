-- ============================================================
-- Audit and compliance queries
-- ============================================================


-- Retrieve the audit trail for a resource.
SELECT
    a.audit_id,
    a.tenant_id,
    a.actor_user_id,
    a.actor_type,
    a.actor_subject,
    a.action,
    a.resource_type,
    a.resource_id,
    a.outcome,
    a.request_id,
    a.correlation_id,
    a.command_id,
    a.command_sequence,
    a.source_service,
    a.occurred_at,
    a.payload
FROM audit_logs a
WHERE a.tenant_id = $1
  AND a.resource_type = $2
  AND a.resource_id = $3
ORDER BY a.occurred_at ASC, a.audit_id ASC;


-- Mission audit trail.
SELECT
    a.audit_id,
    a.actor_type,
    a.actor_user_id,
    a.action,
    a.outcome,
    a.command_id,
    a.command_sequence,
    a.source_service,
    a.occurred_at,
    a.payload
FROM audit_logs a
WHERE a.tenant_id = $1
  AND a.mission_id = $2
ORDER BY
    a.occurred_at ASC,
    a.command_sequence ASC NULLS FIRST,
    a.audit_id ASC;


-- Drone command audit trail.
SELECT
    a.audit_id,
    a.actor_type,
    a.actor_subject,
    a.action,
    a.outcome,
    a.command_id,
    a.command_sequence,
    a.request_id,
    a.correlation_id,
    a.source_service,
    a.occurred_at
FROM audit_logs a
WHERE a.tenant_id = $1
  AND a.drone_id = $2
ORDER BY
    a.occurred_at DESC
LIMIT $3
OFFSET $4;


-- Human takeover / resume history.
SELECT
    a.audit_id,
    a.mission_id,
    a.drone_id,
    a.actor_user_id,
    a.actor_type,
    a.action,
    a.outcome,
    a.request_id,
    a.correlation_id,
    a.occurred_at,
    a.payload
FROM audit_logs a
WHERE a.tenant_id = $1
  AND a.action IN (
      'human.takeover',
      'human.resume'
  )
  AND a.occurred_at >= $2
  AND a.occurred_at < $3
ORDER BY a.occurred_at DESC;


-- Autonomous decision / safety audit activity.
SELECT
    a.audit_id,
    a.mission_id,
    a.drone_id,
    a.actor_type,
    a.action,
    a.outcome,
    a.command_id,
    a.command_sequence,
    a.source_service,
    a.occurred_at,
    a.payload
FROM audit_logs a
WHERE a.region_id = $1
  AND a.actor_type IN (
      'autonomy_engine',
      'safety_engine'
  )
  AND a.occurred_at >= $2
  AND a.occurred_at < $3
ORDER BY a.occurred_at DESC;


-- Security-sensitive audit events.
SELECT
    a.audit_id,
    a.tenant_id,
    a.actor_user_id,
    a.actor_type,
    a.action,
    a.resource_type,
    a.resource_id,
    a.outcome,
    a.source_ip,
    a.source_service,
    a.occurred_at,
    a.payload
FROM audit_logs a
WHERE a.tenant_id = $1
  AND a.action IN (
      'command.execute',
      'command.reject',
      'command.sign',
      'command.replay',
      'human.takeover',
      'human.resume',
      'autonomy.enable',
      'autonomy.disable',
      'safety.shutdown',
      'policy.activate',
      'policy.suspend',
      'permission.grant',
      'permission.revoke'
  )
  AND a.occurred_at >= $2
  AND a.occurred_at < $3
ORDER BY a.occurred_at DESC;


-- Failed / denied actions requiring investigation.
SELECT
    a.audit_id,
    a.tenant_id,
    a.actor_type,
    a.actor_subject,
    a.action,
    a.resource_type,
    a.resource_id,
    a.outcome,
    a.request_id,
    a.correlation_id,
    a.source_service,
    a.occurred_at,
    a.payload
FROM audit_logs a
WHERE a.tenant_id = $1
  AND a.outcome IN (
      'failure',
      'rejected',
      'denied',
      'error'
  )
  AND a.occurred_at >= $2
  AND a.occurred_at < $3
ORDER BY a.occurred_at DESC
LIMIT $4;


-- Verify audit hash-chain continuity.
--
-- Hash calculation itself is intentionally performed by the audit
-- service because canonical serialization and cryptographic hashing
-- belong to the application security boundary.
SELECT
    audit_id,
    occurred_at,
    previous_hash,
    entry_hash,
    LAG(entry_hash) OVER (
        ORDER BY occurred_at, audit_id
    ) AS expected_previous_hash
FROM audit_logs
WHERE tenant_id = $1
ORDER BY occurred_at ASC, audit_id ASC;