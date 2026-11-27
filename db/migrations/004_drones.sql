CREATE TABLE drones (
    drone_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    fleet_id UUID,

    region_id VARCHAR(64) NOT NULL,

    registration_number VARCHAR(128) NOT NULL,

    manufacturer VARCHAR(160) NOT NULL,
    model VARCHAR(160) NOT NULL,

    serial_number VARCHAR(160),

    status VARCHAR(40) NOT NULL DEFAULT 'offline',

    autonomy_capability VARCHAR(40) NOT NULL DEFAULT 'manual',

    operational_mode VARCHAR(40) NOT NULL DEFAULT 'human_controlled',

    current_mission_id UUID,

    location GEOGRAPHY(POINTZ, 4326),

    altitude_meters NUMERIC(10, 2),

    battery_percentage NUMERIC(5, 2),

    battery_remaining_wh NUMERIC(12, 3),

    health_status VARCHAR(40) NOT NULL DEFAULT 'unknown',

    last_telemetry_at TIMESTAMPTZ,

    last_command_at TIMESTAMPTZ,

    firmware_version VARCHAR(128),

    device_certificate_fingerprint VARCHAR(256),

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    version BIGINT NOT NULL DEFAULT 1,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT drones_registration_uq
        UNIQUE (tenant_id, registration_number),

    CONSTRAINT drones_status_chk
        CHECK (
            status IN (
                'offline',
                'online',
                'ready',
                'in_flight',
                'maintenance',
                'grounded',
                'retired',
                'emergency'
            )
        ),

    CONSTRAINT drones_autonomy_capability_chk
        CHECK (
            autonomy_capability IN (
                'manual',
                'semi_autonomous',
                'fully_autonomous',
                'unsupported'
            )
        ),

    CONSTRAINT drones_operational_mode_chk
        CHECK (
            operational_mode IN (
                'human_controlled',
                'semi_autonomous',
                'fully_autonomous',
                'emergency'
            )
        ),

    CONSTRAINT drones_battery_chk
        CHECK (
            battery_percentage IS NULL
            OR (
                battery_percentage >= 0
                AND battery_percentage <= 100
            )
        ),

    CONSTRAINT drones_altitude_chk
        CHECK (
            altitude_meters IS NULL
            OR altitude_meters >= -100
        ),

    CONSTRAINT drones_version_chk
        CHECK (version > 0)
);

CREATE INDEX drones_tenant_idx
    ON drones (tenant_id);

CREATE INDEX drones_region_status_idx
    ON drones (region_id, status);

CREATE INDEX drones_fleet_idx
    ON drones (fleet_id)
    WHERE fleet_id IS NOT NULL;

CREATE INDEX drones_current_mission_idx
    ON drones (current_mission_id)
    WHERE current_mission_id IS NOT NULL;

CREATE INDEX drones_last_telemetry_idx
    ON drones (last_telemetry_at);

CREATE INDEX drones_location_gist_idx
    ON drones USING GIST ((location::geometry));

CREATE UNIQUE INDEX drones_tenant_serial_uq
    ON drones (tenant_id, serial_number)
    WHERE serial_number IS NOT NULL;

CREATE UNIQUE INDEX drones_certificate_fingerprint_uq
    ON drones (device_certificate_fingerprint)
    WHERE device_certificate_fingerprint IS NOT NULL;

CREATE TRIGGER drones_set_updated_at
BEFORE UPDATE ON drones
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();