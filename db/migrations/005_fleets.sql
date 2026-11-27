CREATE TABLE fleets (
    fleet_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    region_id VARCHAR(64) NOT NULL,

    name VARCHAR(200) NOT NULL,

    status VARCHAR(40) NOT NULL DEFAULT 'active',

    operation_mode VARCHAR(40) NOT NULL DEFAULT 'human_controlled',

    description TEXT,

    max_concurrent_missions INTEGER,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    version BIGINT NOT NULL DEFAULT 1,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fleets_status_chk
        CHECK (
            status IN (
                'active',
                'degraded',
                'suspended',
                'maintenance',
                'retired'
            )
        ),

    CONSTRAINT fleets_operation_mode_chk
        CHECK (
            operation_mode IN (
                'human_controlled',
                'semi_autonomous',
                'fully_autonomous'
            )
        ),

    CONSTRAINT fleets_capacity_chk
        CHECK (
            max_concurrent_missions IS NULL
            OR max_concurrent_missions > 0
        ),

    CONSTRAINT fleets_version_chk
        CHECK (version > 0)
);

CREATE UNIQUE INDEX fleets_tenant_name_uq
    ON fleets (tenant_id, LOWER(name));

CREATE INDEX fleets_region_status_idx
    ON fleets (region_id, status);

CREATE INDEX fleets_tenant_idx
    ON fleets (tenant_id);

CREATE TRIGGER fleets_set_updated_at
BEFORE UPDATE ON fleets
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();

-- Establish foreign key from drones -> fleets now that fleets exists.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'drones_fleet_fk'
          AND conrelid = 'drones'::regclass
    ) THEN
        ALTER TABLE drones
            ADD CONSTRAINT drones_fleet_fk
            FOREIGN KEY (fleet_id)
            REFERENCES fleets(fleet_id)
            ON DELETE SET NULL;
    END IF;
END
$$;