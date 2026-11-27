BEGIN;

INSERT INTO airspace_zones (
    airspace_id,
    tenant_id,
    region_id,
    name,
    status,
    restriction_type,
    geometry,
    min_altitude_meters,
    max_altitude_meters,
    effective_from,
    effective_until,
    priority,
    regulatory_source,
    metadata
)
VALUES
(
    '60000000-0000-0000-0000-000000000001',
    NULL,
    'ap-south-1',
    'Pune Development Operations Zone',
    'active',
    'open',
    ST_GeogFromText(
        'POLYGON Z((
            73.8400 18.5000 0,
            73.8750 18.5000 0,
            73.8750 18.5400 0,
            73.8400 18.5400 0,
            73.8400 18.5000 0
        ))'
    ),
    0,
    120,
    CURRENT_TIMESTAMP - INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '365 days',
    20,
    'development-fixture',
    '{"seed":true,"environment":"development"}'
),
(
    '60000000-0000-0000-0000-000000000002',
    NULL,
    'ap-south-1',
    'Pune Restricted Test Corridor',
    'active',
    'restricted',
    ST_GeogFromText(
        'POLYGON Z((
            73.8500 18.5150 0,
            73.8600 18.5150 0,
            73.8600 18.5250 0,
            73.8500 18.5250 0,
            73.8500 18.5150 0
        ))'
    ),
    50,
    90,
    CURRENT_TIMESTAMP - INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '180 days',
    80,
    'development-fixture',
    '{"seed":true,"requires_reservation":true}'
),
(
    '60000000-0000-0000-0000-000000000003',
    NULL,
    'eu-west-1',
    'Dublin Development Operations Zone',
    'active',
    'open',
    ST_GeogFromText(
        'POLYGON Z((
            -6.2800 53.3350 0,
            -6.2400 53.3350 0,
            -6.2400 53.3650 0,
            -6.2800 53.3650 0,
            -6.2800 53.3350 0
        ))'
    ),
    0,
    100,
    CURRENT_TIMESTAMP - INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '365 days',
    20,
    'development-fixture',
    '{"seed":true,"environment":"development"}'
)
ON CONFLICT (airspace_id) DO UPDATE
SET
    region_id = EXCLUDED.region_id,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    restriction_type = EXCLUDED.restriction_type,
    geometry = EXCLUDED.geometry,
    min_altitude_meters = EXCLUDED.min_altitude_meters,
    max_altitude_meters = EXCLUDED.max_altitude_meters,
    effective_from = EXCLUDED.effective_from,
    effective_until = EXCLUDED.effective_until,
    priority = EXCLUDED.priority,
    regulatory_source = EXCLUDED.regulatory_source,
    metadata = EXCLUDED.metadata;

COMMIT;