BEGIN;

INSERT INTO pilots (
    pilot_id,
    tenant_id,
    user_id,
    license_number,
    licensing_authority,
    status,
    certification_level,
    certifications,
    permitted_regions,
    expires_at,
    metadata
)
VALUES
(
    '50000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000002',
    'DGCA-SEED-001',
    'DGCA',
    'active',
    'advanced',
    '[
        {"type":"commercial_uav","status":"valid"},
        {"type":"beyond_visual_line_of_sight","status":"valid"},
        {"type":"night_operations","status":"valid"}
    ]'::jsonb,
    '["ap-south-1"]'::jsonb,
    CURRENT_TIMESTAMP + INTERVAL '365 days',
    '{"seed":true}'
),
(
    '50000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000003',
    '20000000-0000-0000-0000-000000000003',
    'IAA-SEED-001',
    'IAA',
    'active',
    'standard',
    '[
        {"type":"commercial_uav","status":"valid"}
    ]'::jsonb,
    '["eu-west-1"]'::jsonb,
    CURRENT_TIMESTAMP + INTERVAL '365 days',
    '{"seed":true}'
)
ON CONFLICT (pilot_id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    user_id = EXCLUDED.user_id,
    license_number = EXCLUDED.license_number,
    licensing_authority = EXCLUDED.licensing_authority,
    status = EXCLUDED.status,
    certification_level = EXCLUDED.certification_level,
    certifications = EXCLUDED.certifications,
    permitted_regions = EXCLUDED.permitted_regions,
    expires_at = EXCLUDED.expires_at,
    metadata = EXCLUDED.metadata;

INSERT INTO pilot_drone_assignments (
    pilot_id,
    drone_id,
    assignment_type,
    valid_from,
    valid_until
)
VALUES
(
    '50000000-0000-0000-0000-000000000001',
    '30000000-0000-0000-0000-000000000001',
    'authorized',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP + INTERVAL '365 days'
),
(
    '50000000-0000-0000-0000-000000000002',
    '30000000-0000-0000-0000-000000000003',
    'primary',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP + INTERVAL '365 days'
)
ON CONFLICT (pilot_id, drone_id) DO UPDATE
SET
    assignment_type = EXCLUDED.assignment_type,
    valid_from = EXCLUDED.valid_from,
    valid_until = EXCLUDED.valid_until;

COMMIT;