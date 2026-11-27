CREATE TABLE airspace_reservations (
    reservation_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    mission_id UUID NOT NULL
        REFERENCES missions(mission_id)
        ON DELETE CASCADE,

    region_id VARCHAR(64) NOT NULL,

    airspace_id UUID
        REFERENCES airspace_zones(airspace_id)
        ON DELETE SET NULL,

    status VARCHAR(40) NOT NULL DEFAULT 'requested',

    reservation_geometry GEOGRAPHY(POLYGON, 4326),

    min_altitude_meters NUMERIC(10, 2),
    max_altitude_meters NUMERIC(10, 2),

    reserved_from TIMESTAMPTZ NOT NULL,
    reserved_until TIMESTAMPTZ NOT NULL,

    priority INTEGER NOT NULL DEFAULT 50,

    reservation_token VARCHAR(256),

    conflict_resolution JSONB NOT NULL DEFAULT '{}'::jsonb,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    version BIGINT NOT NULL DEFAULT 1,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT reservations_status_chk
        CHECK (
            status IN (
                'requested',
                'pending',
                'confirmed',
                'active',
                'released',
                'expired',
                'cancelled',
                'rejected',
                'conflicted'
            )
        ),

    CONSTRAINT reservations_period_chk
        CHECK (reserved_until > reserved_from),

    CONSTRAINT reservations_altitude_chk
        CHECK (
            max_altitude_meters IS NULL
            OR min_altitude_meters IS NULL
            OR max_altitude_meters >= min_altitude_meters
        ),

    CONSTRAINT reservations_priority_chk
        CHECK (priority BETWEEN 0 AND 100)
);

CREATE UNIQUE INDEX reservations_token_uq
    ON airspace_reservations (reservation_token)
    WHERE reservation_token IS NOT NULL;

CREATE INDEX reservations_mission_idx
    ON airspace_reservations (mission_id);

CREATE INDEX reservations_region_status_idx
    ON airspace_reservations (region_id, status);

CREATE INDEX reservations_period_idx
    ON airspace_reservations (
        region_id,
        reserved_from,
        reserved_until
    );

CREATE INDEX reservations_geometry_gist_idx
    ON airspace_reservations USING GIST ((reservation_geometry::geometry))
    WHERE reservation_geometry IS NOT NULL;

CREATE INDEX reservations_airspace_idx
    ON airspace_reservations (airspace_id)
    WHERE airspace_id IS NOT NULL;

CREATE INDEX reservations_active_idx
    ON airspace_reservations (region_id, reserved_from, reserved_until)
    WHERE status IN (
        'confirmed',
        'active'
    );

CREATE TRIGGER airspace_reservations_set_updated_at
BEFORE UPDATE ON airspace_reservations
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();

-- Attach missions.reservation_id foreign key now that airspace_reservations exists.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'missions_reservation_fk'
          AND conrelid = 'missions'::regclass
    ) THEN
        ALTER TABLE missions
            ADD CONSTRAINT missions_reservation_fk
            FOREIGN KEY (reservation_id)
            REFERENCES airspace_reservations(reservation_id)
            ON DELETE SET NULL;
    END IF;
END
$$;