CREATE TABLE incidents (
    incident_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID
        REFERENCES tenants(tenant_id)
        ON DELETE SET NULL,

    region_id VARCHAR(64) NOT NULL,

    mission_id UUID
        REFERENCES missions(mission_id)
        ON DELETE SET NULL,

    drone_id UUID
        REFERENCES drones(drone_id)
        ON DELETE SET NULL,

    fleet_id UUID
        REFERENCES fleets(fleet_id)
        ON DELETE SET NULL,

    incident_type VARCHAR(80) NOT NULL,

    severity VARCHAR(30) NOT NULL,

    status VARCHAR(40) NOT NULL DEFAULT 'open',

    source VARCHAR(80) NOT NULL,

    title VARCHAR(300) NOT NULL,

    description TEXT,

    detected_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    acknowledged_at TIMESTAMPTZ,

    resolved_at TIMESTAMPTZ,

    acknowledged_by UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    resolved_by UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    location GEOGRAPHY(POINTZ, 4326),

    safety_violation BOOLEAN NOT NULL DEFAULT FALSE,

    emergency BOOLEAN NOT NULL DEFAULT FALSE,

    root_cause TEXT,

    remediation TEXT,

    evidence JSONB NOT NULL DEFAULT '{}'::jsonb,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT incidents_severity_chk
        CHECK (
            severity IN (
                'info',
                'low',
                'medium',
                'high',
                'critical'
            )
        ),

    CONSTRAINT incidents_status_chk
        CHECK (
            status IN (
                'open',
                'acknowledged',
                'investigating',
                'mitigated',
                'resolved',
                'closed'
            )
        ),

    CONSTRAINT incidents_resolution_period_chk
        CHECK (
            resolved_at IS NULL
            OR resolved_at >= detected_at
        ),

    CONSTRAINT incidents_ack_period_chk
        CHECK (
            acknowledged_at IS NULL
            OR acknowledged_at >= detected_at
        )
);

CREATE INDEX incidents_region_status_idx
    ON incidents (region_id, status);

CREATE INDEX incidents_severity_status_idx
    ON incidents (severity, status);

CREATE INDEX incidents_mission_idx
    ON incidents (mission_id);

CREATE INDEX incidents_drone_idx
    ON incidents (drone_id);

CREATE INDEX incidents_fleet_idx
    ON incidents (fleet_id);

CREATE INDEX incidents_detected_at_idx
    ON incidents (detected_at DESC);

CREATE INDEX incidents_active_idx
    ON incidents (region_id, severity, detected_at DESC)
    WHERE status NOT IN ('resolved', 'closed');

CREATE INDEX incidents_location_gist_idx
    ON incidents USING GIST (location);

CREATE TRIGGER incidents_set_updated_at
BEFORE UPDATE ON incidents
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();