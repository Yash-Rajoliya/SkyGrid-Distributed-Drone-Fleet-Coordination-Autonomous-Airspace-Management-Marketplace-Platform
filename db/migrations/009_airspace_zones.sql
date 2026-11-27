CREATE TABLE airspace_zones (
    airspace_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID
        REFERENCES tenants(tenant_id)
        ON DELETE SET NULL,

    region_id VARCHAR(64) NOT NULL,

    name VARCHAR(200) NOT NULL,

    status VARCHAR(40) NOT NULL DEFAULT 'active',

    restriction_type VARCHAR(60) NOT NULL,

    geometry GEOGRAPHY(POLYGON, 4326) NOT NULL,

    min_altitude_meters NUMERIC(10, 2),
    max_altitude_meters NUMERIC(10, 2),

    effective_from TIMESTAMPTZ NOT NULL,
    effective_until TIMESTAMPTZ,

    priority INTEGER NOT NULL DEFAULT 50,

    regulatory_source VARCHAR(255),

    version BIGINT NOT NULL DEFAULT 1,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT airspace_status_chk
        CHECK (
            status IN (
                'active',
                'inactive',
                'suspended',
                'expired'
            )
        ),

    CONSTRAINT airspace_restriction_type_chk
        CHECK (
            restriction_type IN (
                'open',
                'restricted',
                'prohibited',
                'temporary_restriction',
                'corridor',
                'emergency',
                'regulatory'
            )
        ),

    CONSTRAINT airspace_altitude_chk
        CHECK (
            max_altitude_meters IS NULL
            OR min_altitude_meters IS NULL
            OR max_altitude_meters >= min_altitude_meters
        ),

    CONSTRAINT airspace_period_chk
        CHECK (
            effective_until IS NULL
            OR effective_until > effective_from
        ),

    CONSTRAINT airspace_priority_chk
        CHECK (priority BETWEEN 0 AND 100)
);

CREATE UNIQUE INDEX airspace_region_name_effective_uq
    ON airspace_zones (region_id, LOWER(name), effective_from);

CREATE INDEX airspace_region_status_idx
    ON airspace_zones (region_id, status);

CREATE INDEX airspace_effective_period_idx
    ON airspace_zones (effective_from, effective_until);

CREATE INDEX airspace_geometry_gist_idx
    ON airspace_zones USING GIST ((geometry::geometry));

CREATE INDEX airspace_altitude_idx
    ON airspace_zones (
        region_id,
        min_altitude_meters,
        max_altitude_meters
    );

CREATE TRIGGER airspace_zones_set_updated_at
BEFORE UPDATE ON airspace_zones
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();