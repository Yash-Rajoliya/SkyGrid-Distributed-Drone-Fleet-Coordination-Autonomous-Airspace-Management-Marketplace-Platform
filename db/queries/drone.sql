-- ============================================================
-- Drone queries
-- ============================================================


-- Get current operational state.
SELECT
    d.drone_id,
    d.tenant_id,
    d.fleet_id,
    d.region_id,
    d.registration_number,
    d.manufacturer,
    d.model,
    d.status,
    d.autonomy_capability,
    d.operational_mode,
    d.current_mission_id,
    ST_X(d.location::geometry) AS longitude,
    ST_Y(d.location::geometry) AS latitude,
    ST_Z(d.location::geometry) AS altitude,
    d.altitude_meters,
    d.battery_percentage,
    d.battery_remaining_wh,
    d.health_status,
    d.last_telemetry_at,
    d.last_command_at,
    d.firmware_version,
    d.version,
    d.updated_at
FROM drones d
WHERE d.drone_id = $1
  AND d.tenant_id = $2;


-- Find assignable drones in a region.
SELECT
    d.drone_id,
    d.fleet_id,
    d.registration_number,
    d.status,
    d.autonomy_capability,
    d.battery_percentage,
    d.health_status,
    ST_Distance(
        d.location,
        ST_SetSRID(
            ST_MakePoint($3, $4, $5),
            4326
        )::geography
    ) AS distance_meters
FROM drones d
WHERE d.tenant_id = $1
  AND d.region_id = $2
  AND d.status IN ('online', 'ready')
  AND d.current_mission_id IS NULL
  AND d.battery_percentage >= $6
  AND d.health_status = 'healthy'
ORDER BY distance_meters ASC
LIMIT $7;


-- Find fully autonomous drones ready for assignment.
SELECT
    d.drone_id,
    d.fleet_id,
    d.registration_number,
    d.battery_percentage,
    d.health_status,
    d.last_telemetry_at
FROM drones d
WHERE d.tenant_id = $1
  AND d.region_id = $2
  AND d.status = 'ready'
  AND d.current_mission_id IS NULL
  AND d.autonomy_capability = 'fully_autonomous'
  AND d.battery_percentage >= $3
ORDER BY
    d.battery_percentage DESC,
    d.last_telemetry_at DESC
LIMIT $4;


-- Find stale telemetry.
SELECT
    d.drone_id,
    d.registration_number,
    d.region_id,
    d.status,
    d.last_telemetry_at,
    EXTRACT(
        EPOCH FROM (
            CURRENT_TIMESTAMP - d.last_telemetry_at
        )
    ) AS telemetry_age_seconds
FROM drones d
WHERE d.region_id = $1
  AND (
      d.last_telemetry_at IS NULL
      OR d.last_telemetry_at < CURRENT_TIMESTAMP - ($2 * INTERVAL '1 second')
  )
ORDER BY d.last_telemetry_at NULLS FIRST;


-- Optimistic-lock update for drone state.
UPDATE drones
SET
    status = $3,
    operational_mode = $4,
    battery_percentage = $5,
    health_status = $6,
    last_telemetry_at = $7,
    version = version + 1
WHERE drone_id = $1
  AND tenant_id = $2
  AND version = $8
RETURNING
    drone_id,
    status,
    operational_mode,
    battery_percentage,
    health_status,
    version,
    updated_at;