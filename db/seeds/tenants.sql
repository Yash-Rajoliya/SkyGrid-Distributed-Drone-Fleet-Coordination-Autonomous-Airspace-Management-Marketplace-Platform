-- Deterministic development/demo tenants.
-- These UUIDs are intentionally stable so dependent seed files can reference them.

BEGIN;

INSERT INTO tenants (
    tenant_id,
    parent_tenant_id,
    name,
    slug,
    tenant_type,
    status,
    default_region_id,
    metadata
)
VALUES
(
    '10000000-0000-0000-0000-000000000001',
    NULL,
    'SkyGrid Platform',
    'skygrid-platform',
    'platform',
    'active',
    'ap-south-1',
    '{"environment":"development","seed":true,"description":"Platform control tenant"}'
),
(
    '10000000-0000-0000-0000-000000000002',
    NULL,
    'AeroLogix Operations',
    'aerologix-operations',
    'operator',
    'active',
    'ap-south-1',
    '{"environment":"development","seed":true,"industry":"logistics"}'
),
(
    '10000000-0000-0000-0000-000000000003',
    NULL,
    'Urban Drone Services',
    'urban-drone-services',
    'marketplace_provider',
    'active',
    'eu-west-1',
    '{"environment":"development","seed":true,"industry":"drone-services"}'
)
ON CONFLICT (tenant_id) DO UPDATE
SET
    name = EXCLUDED.name,
    slug = EXCLUDED.slug,
    tenant_type = EXCLUDED.tenant_type,
    status = EXCLUDED.status,
    default_region_id = EXCLUDED.default_region_id,
    metadata = EXCLUDED.metadata;

INSERT INTO users (
    user_id,
    tenant_id,
    external_subject,
    email,
    display_name,
    status,
    mfa_required,
    metadata
)
VALUES
(
    '20000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000001',
    'seed-platform-admin',
    'platform-admin@example.invalid',
    'Platform Administrator',
    'active',
    TRUE,
    '{"seed":true,"role":"platform_admin"}'
),
(
    '20000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000002',
    'seed-operator-admin',
    'operator-admin@example.invalid',
    'AeroLogix Operations Admin',
    'active',
    TRUE,
    '{"seed":true,"role":"operator_admin"}'
),
(
    '20000000-0000-0000-0000-000000000003',
    '10000000-0000-0000-0000-000000000003',
    'seed-marketplace-admin',
    'marketplace-admin@example.invalid',
    'Marketplace Administrator',
    'active',
    TRUE,
    '{"seed":true,"role":"marketplace_admin"}'
)
ON CONFLICT (user_id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    email = EXCLUDED.email,
    display_name = EXCLUDED.display_name,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata;

INSERT INTO user_roles (
    user_id,
    role,
    scope_type,
    scope_id,
    granted_by
)
VALUES
(
    '20000000-0000-0000-0000-000000000001',
    'platform_admin',
    'platform',
    NULL,
    NULL
),
(
    '20000000-0000-0000-0000-000000000002',
    'fleet_operator',
    'tenant',
    '10000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000001'
),
(
    '20000000-0000-0000-0000-000000000003',
    'marketplace_admin',
    'tenant',
    '10000000-0000-0000-0000-000000000003',
    '20000000-0000-0000-0000-000000000001'
)
ON CONFLICT (user_id, role, scope_type, scope_id) DO NOTHING;

COMMIT;