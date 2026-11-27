CREATE TABLE pilots (
    pilot_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    user_id UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    license_number VARCHAR(160) NOT NULL,
    licensing_authority VARCHAR(200),

    status VARCHAR(40) NOT NULL DEFAULT 'active',

    certification_level VARCHAR(80),

    certifications JSONB NOT NULL DEFAULT '[]'::jsonb,

    permitted_regions JSONB NOT NULL DEFAULT '[]'::jsonb,

    expires_at TIMESTAMPTZ,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT pilots_status_chk
        CHECK (
            status IN (
                'pending',
                'active',
                'suspended',
                'expired',
                'revoked'
            )
        )
);

CREATE UNIQUE INDEX pilots_tenant_license_uq
    ON pilots (tenant_id, license_number);

CREATE UNIQUE INDEX pilots_user_uq
    ON pilots (user_id)
    WHERE user_id IS NOT NULL;

CREATE INDEX pilots_tenant_status_idx
    ON pilots (tenant_id, status);

CREATE INDEX pilots_expiry_idx
    ON pilots (expires_at)
    WHERE expires_at IS NOT NULL;

CREATE TRIGGER pilots_set_updated_at
BEFORE UPDATE ON pilots
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();


CREATE TABLE pilot_drone_assignments (
    pilot_id UUID NOT NULL
        REFERENCES pilots(pilot_id)
        ON DELETE CASCADE,

    drone_id UUID NOT NULL
        REFERENCES drones(drone_id)
        ON DELETE CASCADE,

    assignment_type VARCHAR(40) NOT NULL DEFAULT 'authorized',

    valid_from TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    valid_until TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (pilot_id, drone_id),

    CONSTRAINT pilot_assignment_type_chk
        CHECK (
            assignment_type IN (
                'authorized',
                'primary',
                'backup'
            )
        ),

    CONSTRAINT pilot_assignment_period_chk
        CHECK (
            valid_until IS NULL
            OR valid_until > valid_from
        )
);

CREATE INDEX pilot_drone_assignments_drone_idx
    ON pilot_drone_assignments (drone_id);