CREATE TABLE safety_policies (
    safety_policy_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID
        REFERENCES tenants(tenant_id)
        ON DELETE SET NULL,

    region_id VARCHAR(64) NOT NULL,

    name VARCHAR(200) NOT NULL,

    description TEXT,

    status VARCHAR(40) NOT NULL DEFAULT 'draft',

    version BIGINT NOT NULL DEFAULT 1,

    min_battery_percentage NUMERIC(5, 2),

    max_speed_mps NUMERIC(10, 3),

    min_altitude_meters NUMERIC(10, 2),

    max_altitude_meters NUMERIC(10, 2),

    minimum_separation_meters NUMERIC(10, 2),

    maximum_weather_risk_score NUMERIC(8, 4),

    geofence_enforcement BOOLEAN NOT NULL DEFAULT TRUE,

    collision_avoidance_required BOOLEAN NOT NULL DEFAULT TRUE,

    command_authorization_required BOOLEAN NOT NULL DEFAULT TRUE,

    emergency_preemption_enabled BOOLEAN NOT NULL DEFAULT TRUE,

    rules JSONB NOT NULL DEFAULT '{}'::jsonb,

    valid_from TIMESTAMPTZ,
    valid_until TIMESTAMPTZ,

    created_by UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    approved_by UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    approved_at TIMESTAMPTZ,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT safety_policy_status_chk
        CHECK (
            status IN (
                'draft',
                'pending_approval',
                'approved',
                'active',
                'suspended',
                'retired'
            )
        ),

    CONSTRAINT safety_policy_battery_chk
        CHECK (
            min_battery_percentage IS NULL
            OR min_battery_percentage BETWEEN 0 AND 100
        ),

    CONSTRAINT safety_policy_speed_chk
        CHECK (
            max_speed_mps IS NULL
            OR max_speed_mps >= 0
        ),

    CONSTRAINT safety_policy_altitude_chk
        CHECK (
            max_altitude_meters IS NULL
            OR min_altitude_meters IS NULL
            OR max_altitude_meters >= min_altitude_meters
        ),

    CONSTRAINT safety_policy_separation_chk
        CHECK (
            minimum_separation_meters IS NULL
            OR minimum_separation_meters >= 0
        ),

    CONSTRAINT safety_policy_weather_chk
        CHECK (
            maximum_weather_risk_score IS NULL
            OR maximum_weather_risk_score >= 0
        ),

    CONSTRAINT safety_policy_period_chk
        CHECK (
            valid_until IS NULL
            OR valid_from IS NULL
            OR valid_until > valid_from
        ),

    CONSTRAINT safety_policy_approval_chk
        CHECK (
            status NOT IN ('approved', 'active')
            OR approved_by IS NOT NULL
        )
);

CREATE UNIQUE INDEX safety_policy_tenant_name_version_uq
    ON safety_policies (
        tenant_id,
        LOWER(name),
        version
    );

CREATE INDEX safety_policy_region_status_idx
    ON safety_policies (region_id, status);

CREATE INDEX safety_policy_active_idx
    ON safety_policies (
        region_id,
        status
    )
    WHERE status = 'active';

CREATE TRIGGER safety_policies_set_updated_at
BEFORE UPDATE ON safety_policies
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();