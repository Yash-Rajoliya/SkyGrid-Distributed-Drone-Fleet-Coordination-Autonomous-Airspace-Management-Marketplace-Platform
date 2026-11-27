-- ============================================================
-- Telemetry query boundary
--
-- High-volume telemetry is intentionally NOT stored in PostgreSQL
-- by the core architecture. These queries operate on the latest
-- telemetry-derived state persisted in the drones table.
--
-- Historical telemetry should be queried through the telemetry
-- storage/query service backed by Kafka/S3/OpenSearch as defined
-- by the platform architecture.
-- ============================================================


-- Current telemetry-derived state for a fleet.
SELECT
    d.drone_id,
    d.registration_number,
    d.status,
    d.operational_mode,
    ST_X(d.location::geometry) AS longitude,
    ST_Y(d.location::geometry) AS latitude,
    ST_Z(d.location::geometry) AS altitude,
    d.altitude_meters,
    d.battery_percentage,
    d.battery_remaining_wh,
    d.health_status,
    d.last_telemetry_at,
    EXTRACT(
        EPOCH FROM (
            CURRENT_TIMESTAMP - d.last_telemetry_at
        )
    ) AS telemetry_age_seconds
FROM drones d
WHERE d.fleet_id = $1
ORDER BY d.last_telemetry_at DESC NULLS LAST;


-- Current regional fleet telemetry health.
SELECT
    d.region_id,
    COUNT(*) AS total_drones,
    COUNT(*) FILTER (
        WHERE d.last_telemetry_at >=
            CURRENT_TIMESTAMP - ($2 * INTERVAL '1 second')
    ) AS fresh_telemetry_drones,
    COUNT(*) FILTER (
        WHERE d.last_telemetry_at IS NULL
           OR d.last_telemetry_at <
                CURRENT_TIMESTAMP - ($2 * INTERVAL '1 second')
    ) AS stale_telemetry_drones,
    AVG(d.battery_percentage)
        FILTER (WHERE d.battery_percentage IS NOT NULL)
        AS average_battery_percentage
FROM drones d
WHERE d.region_id = $1
GROUP BY d.region_id;


-- Find drones with critically low battery.
SELECT
    d.drone_id,
    d.fleet_id,
    d.registration_number,
    d.region_id,
    d.status,
    d.battery_percentage,
    d.battery_remaining_wh,
    d.current_mission_id
FROM drones d
WHERE d.region_id = $1
  AND d.battery_percentage IS NOT NULL
  AND d.battery_percentage <= $2
ORDER BY d.battery_percentage ASC;


-- Find drones whose telemetry timestamp is too old for active flight.
SELECT
    d.drone_id,
    d.fleet_id,
    d.registration_number,
    d.current_mission_id,
    d.last_telemetry_at,
    EXTRACT(
        EPOCH FROM (
            CURRENT_TIMESTAMP - d.last_telemetry_at
        )
    ) AS telemetry_age_seconds
FROM drones d
WHERE d.region_id = $1
  AND d.status = 'in_flight'
  AND (
      d.last_telemetry_at IS NULL
      OR d.last_telemetry_at <
          CURRENT_TIMESTAMP - ($2 * INTERVAL '1 second')
  )
ORDER BY d.last_telemetry_at NULLS FIRST;


-- Nearest active drones to a location.
SELECT
    d.drone_id,
    d.fleet_id,
    d.registration_number,
    d.status,
    d.battery_percentage,
    ST_Distance(
        d.location,
        ST_SetSRID(
            ST_MakePoint($2, $3, $4),
            4326
        )::geography
    ) AS distance_meters
FROM drones d
WHERE d.region_id = $1
  AND d.location IS NOT NULL
  AND d.status IN ('online', 'ready', 'in_flight')
ORDER BY distance_meters ASC
LIMIT $5;