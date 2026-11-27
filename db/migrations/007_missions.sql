CREATE TABLE missions (
    mission_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    region_id VARCHAR(64) NOT NULL,

    fleet_id UUID
        REFERENCES fleets(fleet_id)
        ON DELETE SET NULL,

    drone_id UUID
        REFERENCES drones(drone_id)
        ON DELETE SET NULL,

    pilot_id UUID
        REFERENCES pilots(pilot_id)
        ON DELETE SET NULL,

    created_by UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    mission_type VARCHAR(80) NOT NULL,

    mode VARCHAR(40) NOT NULL DEFAULT 'human_controlled',

    priority INTEGER NOT NULL DEFAULT 50,

    status VARCHAR(40) NOT NULL DEFAULT 'created',

    origin GEOGRAPHY(POINTZ, 4326),
    destination GEOGRAPHY(POINTZ, 4326),

    requested_start_at TIMESTAMPTZ,
    requested_end_at TIMESTAMPTZ,

    actual_start_at TIMESTAMPTZ,
    actual_end_at TIMESTAMPTZ,

    route_id UUID,

    route_version INTEGER,

    reservation_id UUID,

    autonomy_policy_id UUID,

    safety_policy_id UUID,

    cancellation_reason TEXT,

    failure_reason TEXT,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    version BIGINT NOT NULL DEFAULT 1,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT missions_mode_chk
        CHECK (
            mode IN (
                'human_controlled',
                'semi_autonomous',
                'fully_autonomous'
            )
        ),

    CONSTRAINT missions_status_chk
        CHECK (
            status IN (
                'created',
                'pending_assignment',
                'assigned',
                'reserved',
                'planned',
                'ready',
                'started',
                'paused',
                'replanning',
                'completed',
                'failed',
                'cancelled',
                'emergency'
            )
        ),

    CONSTRAINT missions_priority_chk
        CHECK (
            priority BETWEEN 0 AND 100
        ),

    CONSTRAINT missions_requested_period_chk
        CHECK (
            requested_end_at IS NULL
            OR requested_start_at IS NULL
            OR requested_end_at > requested_start_at
        ),

    CONSTRAINT missions_actual_period_chk
        CHECK (
            actual_end_at IS NULL
            OR actual_start_at IS NULL
            OR actual_end_at >= actual_start_at
        ),

    CONSTRAINT missions_version_chk
        CHECK (version > 0)
);

CREATE INDEX missions_tenant_status_idx
    ON missions (tenant_id, status);

CREATE INDEX missions_region_status_idx
    ON missions (region_id, status);

CREATE INDEX missions_fleet_status_idx
    ON missions (fleet_id, status)
    WHERE fleet_id IS NOT NULL;

CREATE INDEX missions_drone_status_idx
    ON missions (drone_id, status)
    WHERE drone_id IS NOT NULL;

CREATE INDEX missions_pilot_status_idx
    ON missions (pilot_id, status)
    WHERE pilot_id IS NOT NULL;

CREATE INDEX missions_requested_start_idx
    ON missions (requested_start_at);

CREATE INDEX missions_active_idx
    ON missions (region_id, status)
    WHERE status IN (
        'assigned',
        'reserved',
        'planned',
        'ready',
        'started',
        'paused',
        'replanning',
        'emergency'
    );

CREATE INDEX missions_origin_gist_idx
    ON missions USING GIST ((origin::geometry))
    WHERE origin IS NOT NULL;

CREATE INDEX missions_destination_gist_idx
    ON missions USING GIST ((destination::geometry))
    WHERE destination IS NOT NULL;

CREATE TRIGGER missions_set_updated_at
BEFORE UPDATE ON missions
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();

-- Establish foreign key from drones.current_mission_id -> missions.mission_id now that missions exists.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'drones_current_mission_fk'
          AND conrelid = 'drones'::regclass
    ) THEN
        ALTER TABLE drones
            ADD CONSTRAINT drones_current_mission_fk
            FOREIGN KEY (current_mission_id)
            REFERENCES missions(mission_id)
            ON DELETE SET NULL;
    END IF;
END
$$;