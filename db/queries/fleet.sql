-- ============================================================
-- Fleet queries
-- Parameters use PostgreSQL positional placeholders: $1, $2...
-- ============================================================


-- Get a fleet with aggregate operational state.
SELECT
    f.fleet_id,
    f.tenant_id,
    f.region_id,
    f.name,
    f.status,
    f.operation_mode,
    f.max_concurrent_missions,
    COUNT(d.drone_id) AS drone_count,
    COUNT(d.drone_id) FILTER (
        WHERE d.status IN ('online', 'ready', 'in_flight')
    ) AS operational_drone_count,
    COUNT(d.drone_id) FILTER (
        WHERE d.status = 'in_flight'
    ) AS airborne_drone_count,
    COUNT(d.drone_id) FILTER (
        WHERE d.autonomy_capability IN (
            'semi_autonomous',
            'fully_autonomous'
        )
    ) AS autonomous_capable_drone_count
FROM fleets f
LEFT JOIN drones d
    ON d.fleet_id = f.fleet_id
WHERE f.fleet_id = $1
GROUP BY f.fleet_id;


-- List fleets within a region.
SELECT
    f.fleet_id,
    f.tenant_id,
    f.region_id,
    f.name,
    f.status,
    f.operation_mode,
    f.max_concurrent_missions,
    f.created_at,
    f.updated_at
FROM fleets f
WHERE f.tenant_id = $1
  AND f.region_id = $2
ORDER BY f.created_at DESC
LIMIT $3
OFFSET $4;


-- Find fleets capable of autonomous operations.
SELECT
    f.fleet_id,
    f.name,
    f.region_id,
    f.operation_mode,
    COUNT(d.drone_id) AS autonomous_ready_drones
FROM fleets f
JOIN drones d
    ON d.fleet_id = f.fleet_id
WHERE f.tenant_id = $1
  AND f.region_id = $2
  AND f.status = 'active'
  AND f.operation_mode IN (
      'semi_autonomous',
      'fully_autonomous'
  )
  AND d.status = 'ready'
  AND d.autonomy_capability IN (
      'semi_autonomous',
      'fully_autonomous'
  )
  AND d.current_mission_id IS NULL
GROUP BY
    f.fleet_id,
    f.name,
    f.region_id,
    f.operation_mode
ORDER BY autonomous_ready_drones DESC;


-- Fleet mission utilization.
SELECT
    f.fleet_id,
    f.name,
    f.max_concurrent_missions,
    COUNT(m.mission_id) FILTER (
        WHERE m.status IN (
            'assigned',
            'reserved',
            'planned',
            'ready',
            'started',
            'paused',
            'replanning',
            'emergency'
        )
    ) AS active_missions,
    CASE
        WHEN f.max_concurrent_missions IS NULL
            THEN NULL
        WHEN f.max_concurrent_missions = 0
            THEN 0
        ELSE
            ROUND(
                (
                    COUNT(m.mission_id) FILTER (
                        WHERE m.status IN (
                            'assigned',
                            'reserved',
                            'planned',
                            'ready',
                            'started',
                            'paused',
                            'replanning',
                            'emergency'
                        )
                    )::NUMERIC
                    / f.max_concurrent_missions
                ) * 100,
                2
            )
    END AS utilization_percentage
FROM fleets f
LEFT JOIN missions m
    ON m.fleet_id = f.fleet_id
WHERE f.fleet_id = $1
GROUP BY
    f.fleet_id,
    f.name,
    f.max_concurrent_missions;