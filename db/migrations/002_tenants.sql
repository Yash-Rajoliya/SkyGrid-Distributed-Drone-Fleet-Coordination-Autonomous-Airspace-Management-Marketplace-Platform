CREATE TABLE tenants (
    tenant_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    parent_tenant_id UUID
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    name VARCHAR(200) NOT NULL,
    slug VARCHAR(120) NOT NULL,
    tenant_type VARCHAR(40) NOT NULL DEFAULT 'operator',

    status VARCHAR(30) NOT NULL DEFAULT 'active',

    default_region_id VARCHAR(64),

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT tenants_slug_format_chk
        CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,118}[a-z0-9]$'),

    CONSTRAINT tenants_type_chk
        CHECK (
            tenant_type IN (
                'platform',
                'operator',
                'fleet_owner',
                'marketplace_provider',
                'marketplace_consumer',
                'regulator',
                'enterprise'
            )
        ),

    CONSTRAINT tenants_status_chk
        CHECK (
            status IN (
                'active',
                'suspended',
                'disabled',
                'pending'
            )
        )
);

CREATE UNIQUE INDEX tenants_slug_uq
    ON tenants (LOWER(slug));

CREATE INDEX tenants_parent_idx
    ON tenants (parent_tenant_id);

CREATE INDEX tenants_region_idx
    ON tenants (default_region_id);

CREATE INDEX tenants_status_idx
    ON tenants (status);

CREATE TRIGGER tenants_set_updated_at
BEFORE UPDATE ON tenants
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();