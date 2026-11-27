CREATE TABLE routes (
    route_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    mission_id UUID NOT NULL
        REFERENCES missions(mission_id)
        ON DELETE CASCADE,

    region_id VARCHAR(64) NOT NULL,

    version INTEGER NOT NULL,

    status VARCHAR(40) NOT NULL DEFAULT 'generated',

    planning_algorithm VARCHAR(160) NOT NULL,

    planner_model_id VARCHAR(160),
    planner_model_version VARCHAR(160),

    estimated_duration_seconds BIGINT,

    estimated_distance_meters NUMERIC(14, 3),

    generated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    validated_at TIMESTAMPTZ,

    rejected_at TIMESTAMPTZ,

    rejection_reason TEXT,

    airspace_snapshot_version BIGINT,

    weather_snapshot_version BIGINT,

    safety_policy_version BIGINT,

    route_geometry GEOGRAPHY(LINESTRINGZ, 4326),

    waypoints JSONB NOT NULL DEFAULT '[]'::jsonb,

    constraints_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT routes_version_chk
        CHECK (version > 0),

    CONSTRAINT routes_status_chk
        CHECK (
            status IN (
                'generated',
                'validating',
                'validated',
                'rejected',
                'superseded',
                'cancelled'
            )
        ),

    CONSTRAINT routes_duration_chk
        CHECK (
            estimated_duration_seconds IS NULL
            OR estimated_duration_seconds >= 0
        ),

    CONSTRAINT routes_distance_chk
        CHECK (
            estimated_distance_meters IS NULL
            OR estimated_distance_meters >= 0
        ),

    CONSTRAINT routes_validation_period_chk
        CHECK (
            rejected_at IS NULL
            OR validated_at IS NULL
            OR rejected_at >= validated_at
        )
);

CREATE UNIQUE INDEX routes_mission_version_uq
    ON routes (mission_id, version);

CREATE INDEX routes_mission_status_idx
    ON routes (mission_id, status);

CREATE INDEX routes_region_status_idx
    ON routes (region_id, status);

CREATE INDEX routes_geometry_gist_idx
    ON routes USING GIST (route_geometry);

CREATE INDEX routes_generated_at_idx
    ON routes (generated_at);