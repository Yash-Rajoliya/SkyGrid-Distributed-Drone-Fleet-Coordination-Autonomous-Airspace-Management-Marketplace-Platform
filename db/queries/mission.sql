-- ============================================================
-- Mission queries
-- ============================================================


-- Get mission with assigned resources.
SELECT
    m.mission_id,
    m.tenant_id,
    m.region_id,
    m.fleet_id,
    f.name AS fleet_name,
    m.drone_id,
    d.registration_number,
    m.pilot_id,
    m.mission_type,
    m.mode,
    m.priority,
    m.status,
    m.route_id,
    m.route_version,
    m.reservation_id,
    m.autonomy_policy_id,
    m.safety_policy_id,
    m.requested_start_at,
    m.requested_end_at,
    m.actual_start_at,
    m.actual_end_at,
    m.version,
    m.created_at,
    m.updated_at
FROM missions m
LEFT JOIN fleets f
    ON f.fleet_id = m.fleet_id
LEFT JOIN drones d
    ON d.drone_id = m.drone_id
WHERE m.mission_id = $1
  AND m.tenant_id = $2;


-- Mission queue for regional orchestration.
SELECT
    m.mission_id,
    m.tenant_id,
    m.region_id,
    m.fleet_id,
    m.drone_id,
    m.mission_type,
    m.mode,
    m.priority,
    m.status,
    m.requested_start_at,
    m.created_at
FROM missions m
WHERE m.region_id = $1
  AND m.status IN (
      'created',
      'pending_assignment'
  )
ORDER BY
    m.priority DESC,
    m.requested_start_at ASC NULLS LAST,
    m.created_at ASC
LIMIT $2
FOR UPDATE SKIP LOCKED;


-- Active missions for a region.
SELECT
    m.mission_id,
    m.tenant_id,
    m.fleet_id,
    m.drone_id,
    m.mode,
    m.priority,
    m.status,
    m.actual_start_at,
    m.updated_at
FROM missions m
WHERE m.region_id = $1
  AND m.status IN (
      'assigned',
      'reserved',
      'planned',
      'ready',
      'started',
      'paused',
      'replanning',
      'emergency'
  )
ORDER BY
    m.priority DESC,
    m.actual_start_at ASC NULLS LAST;


-- Autonomous missions requiring reconciliation.
SELECT
    m.mission_id,
    m.tenant_id,
    m.region_id,
    m.fleet_id,
    m.drone_id,
    m.mode,
    m.status,
    m.updated_at
FROM missions m
WHERE m.region_id = $1
  AND m.mode IN (
      'semi_autonomous',
      'fully_autonomous'
  )
  AND m.status IN (
      'assigned',
      'reserved',
      'planned',
      'ready',
      'started',
      'paused',
      'replanning',
      'emergency'
  )
  AND m.updated_at < CURRENT_TIMESTAMP - ($2 * INTERVAL '1 second')
ORDER BY m.updated_at ASC
LIMIT $3;


-- Assign a drone using optimistic locking.
UPDATE missions
SET
    drone_id = $3,
    fleet_id = $4,
    status = 'assigned',
    version = version + 1
WHERE mission_id = $1
  AND tenant_id = $2
  AND version = $5
  AND status IN (
      'created',
      'pending_assignment'
  )
RETURNING
    mission_id,
    drone_id,
    fleet_id,
    status,
    version,
    updated_at;


-- Transition mission state.
UPDATE missions
SET
    status = $3,
    actual_start_at = CASE
        WHEN $3 = 'started'
             AND actual_start_at IS NULL
        THEN CURRENT_TIMESTAMP
        ELSE actual_start_at
    END,
    actual_end_at = CASE
        WHEN $3 IN ('completed', 'failed', 'cancelled')
             AND actual_end_at IS NULL
        THEN CURRENT_TIMESTAMP
        ELSE actual_end_at
    END,
    version = version + 1
WHERE mission_id = $1
  AND tenant_id = $2
  AND version = $4
RETURNING
    mission_id,
    status,
    actual_start_at,
    actual_end_at,
    version,
    updated_at;