-- ============================================================
-- Airspace and reservation queries
-- ============================================================


-- Find active airspace restrictions intersecting a point.
SELECT
    a.airspace_id,
    a.region_id,
    a.name,
    a.restriction_type,
    a.min_altitude_meters,
    a.max_altitude_meters,
    a.priority,
    a.effective_from,
    a.effective_until
FROM airspace_zones a
WHERE a.region_id = $1
  AND a.status = 'active'
  AND a.effective_from <= $6
  AND (
      a.effective_until IS NULL
      OR a.effective_until >= $6
  )
  AND ST_Intersects(
      a.geometry,
      ST_SetSRID(
          ST_MakePoint($2, $3, $4),
          4326
      )::geography
  )
  AND (
      a.min_altitude_meters IS NULL
      OR $5 >= a.min_altitude_meters
  )
  AND (
      a.max_altitude_meters IS NULL
      OR $5 <= a.max_altitude_meters
  )
ORDER BY a.priority DESC;


-- Find active reservations overlapping a requested time window.
SELECT
    r.reservation_id,
    r.mission_id,
    r.airspace_id,
    r.status,
    r.reserved_from,
    r.reserved_until,
    r.min_altitude_meters,
    r.max_altitude_meters,
    r.priority
FROM airspace_reservations r
WHERE r.region_id = $1
  AND r.status IN ('confirmed', 'active')
  AND r.reserved_from < $3
  AND r.reserved_until > $2
  AND (
      $4::geography IS NULL
      OR r.reservation_geometry IS NULL
      OR ST_Intersects(
          r.reservation_geometry,
          $4::geography
      )
  )
ORDER BY r.priority DESC, r.reserved_from ASC;


-- Get reservations belonging to a mission.
SELECT
    r.reservation_id,
    r.mission_id,
    r.region_id,
    r.airspace_id,
    r.status,
    r.reserved_from,
    r.reserved_until,
    r.priority,
    r.version
FROM airspace_reservations r
WHERE r.mission_id = $1
ORDER BY r.reserved_from ASC;


-- Insert a reservation.
INSERT INTO airspace_reservations (
    reservation_id,
    tenant_id,
    mission_id,
    region_id,
    airspace_id,
    status,
    reservation_geometry,
    min_altitude_meters,
    max_altitude_meters,
    reserved_from,
    reserved_until,
    priority,
    metadata
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    'requested',
    $6::geography,
    $7,
    $8,
    $9,
    $10,
    $11,
    COALESCE($12::jsonb, '{}'::jsonb)
)
RETURNING
    reservation_id,
    mission_id,
    status,
    reserved_from,
    reserved_until,
    version;


-- Confirm a reservation using optimistic locking.
UPDATE airspace_reservations
SET
    status = 'confirmed',
    reservation_token = $3,
    version = version + 1
WHERE reservation_id = $1
  AND tenant_id = $2
  AND version = $4
  AND status IN ('requested', 'pending')
RETURNING
    reservation_id,
    mission_id,
    status,
    reservation_token,
    version,
    updated_at;