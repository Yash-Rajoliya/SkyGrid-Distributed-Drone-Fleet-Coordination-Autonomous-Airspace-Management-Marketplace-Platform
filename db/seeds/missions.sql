BEGIN;

INSERT INTO missions (
    mission_id,
    tenant_id,
    region_id,
    fleet_id,
    drone_id,
    pilot_id,
    created_by,
    mission_type,
    mode,
    priority,
    status,
    origin,
    destination,
    requested_start_at,
    requested_end_at,
    metadata
)
VALUES
(
    '70000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002',
    'ap-south-1',
    '40000000-0000-0000-0000-000000000001',
    '30000000-0000-0000-0000-000000000001',
    NULL,
    '20000000-0000-0000-0000-000000000002',
    'parcel_delivery',
    'fully_autonomous',
    70,
    'assigned',
    ST_SetSRID(
        ST_MakePoint(73.8567, 18.5204, 25),
        4326
    )::geography,
    ST_SetSRID(
        ST_MakePoint(73.8700, 18.5300, 30),
        4326
    )::geography,
    CURRENT_TIMESTAMP + INTERVAL '10 minutes',
    CURRENT_TIMESTAMP + INTERVAL '90 minutes',
    '{"seed":true,"autonomous":true,"priority_reason":"scheduled_delivery"}'
),
(
    '70000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000002',
    'ap-south-1',
    '40000000-0000-0000-0000-000000000001',
    '30000000-0000-0000-0000-000000000002',
    '50000000-0000-0000-0000-000000000001',
    '20000000-0000-0000-0000-000000000002',
    'inspection',
    'semi_autonomous',
    55,
    'created',
    ST_SetSRID(
        ST_MakePoint(73.8520, 18.5120, 20),
        4326
    )::geography,
    ST_SetSRID(
        ST_MakePoint(73.8650, 18.5280, 25),
        4326
    )::geography,
    CURRENT_TIMESTAMP + INTERVAL '30 minutes',
    CURRENT_TIMESTAMP + INTERVAL '2 hours',
    '{"seed":true,"supervisor_required":true}'
),
(
    '70000000-0000-0000-0000-000000000003',
    '10000000-0000-0000-0000-000000000003',
    'eu-west-1',
    '40000000-0000-0000-0000-000000000002',
    '30000000-0000-0000-0000-000000000003',
    '50000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000003',
    'cargo_transport',
    'human_controlled',
    40,
    'created',
    ST_SetSRID(
        ST_MakePoint(-6.2603, 53.3498, 0),
        4326
    )::geography,
    ST_SetSRID(
        ST_MakePoint(-6.2500, 53.3550, 0),
        4326
    )::geography,
    CURRENT_TIMESTAMP + INTERVAL '60 minutes',
    CURRENT_TIMESTAMP + INTERVAL '3 hours',
    '{"seed":true,"pilot_controlled":true}'
)
ON CONFLICT (mission_id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    region_id = EXCLUDED.region_id,
    fleet_id = EXCLUDED.fleet_id,
    drone_id = EXCLUDED.drone_id,
    pilot_id = EXCLUDED.pilot_id,
    mission_type = EXCLUDED.mission_type,
    mode = EXCLUDED.mode,
    priority = EXCLUDED.priority,
    status = EXCLUDED.status,
    origin = EXCLUDED.origin,
    destination = EXCLUDED.destination,
    requested_start_at = EXCLUDED.requested_start_at,
    requested_end_at = EXCLUDED.requested_end_at,
    metadata = EXCLUDED.metadata;

COMMIT;