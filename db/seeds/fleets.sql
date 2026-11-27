BEGIN;

INSERT INTO fleets (
    fleet_id,
    tenant_id,
    region_id,
    name,
    status,
    operation_mode,
    description,
    max_concurrent_missions,
    metadata
)
VALUES
(
    '40000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002',
    'ap-south-1',
    'AeroLogix Autonomous Fleet',
    'active',
    'fully_autonomous',
    'Development fleet for autonomous logistics operations.',
    500,
    '{"seed":true,"fleet_class":"logistics","autonomous":true}'
),
(
    '40000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000003',
    'eu-west-1',
    'Urban Delivery Fleet',
    'active',
    'semi_autonomous',
    'Development fleet for supervised urban delivery.',
    250,
    '{"seed":true,"fleet_class":"delivery","autonomous":false}'
)
ON CONFLICT (fleet_id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    region_id = EXCLUDED.region_id,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    operation_mode = EXCLUDED.operation_mode,
    description = EXCLUDED.description,
    max_concurrent_missions = EXCLUDED.max_concurrent_missions,
    metadata = EXCLUDED.metadata;

COMMIT;