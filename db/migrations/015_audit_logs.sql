CREATE TABLE audit_logs (
    audit_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID
        REFERENCES tenants(tenant_id)
        ON DELETE SET NULL,

    actor_user_id UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    actor_type VARCHAR(40) NOT NULL DEFAULT 'user',

    actor_subject VARCHAR(255),

    action VARCHAR(160) NOT NULL,

    resource_type VARCHAR(100) NOT NULL,

    resource_id UUID,

    mission_id UUID
        REFERENCES missions(mission_id)
        ON DELETE SET NULL,

    drone_id UUID
        REFERENCES drones(drone_id)
        ON DELETE SET NULL,

    region_id VARCHAR(64),

    outcome VARCHAR(40) NOT NULL,

    request_id VARCHAR(255),

    correlation_id VARCHAR(255),

    idempotency_key VARCHAR(255),

    command_id UUID,

    command_sequence BIGINT,

    source_service VARCHAR(160),

    source_ip INET,

    user_agent TEXT,

    previous_hash BYTEA,

    entry_hash BYTEA,

    payload JSONB NOT NULL DEFAULT '{}'::jsonb,

    occurred_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT audit_actor_type_chk
        CHECK (
            actor_type IN (
                'user',
                'service',
                'autonomy_engine',
                'safety_engine',
                'system',
                'device'
            )
        ),

    CONSTRAINT audit_outcome_chk
        CHECK (
            outcome IN (
                'success',
                'failure',
                'rejected',
                'denied',
                'error'
            )
        ),

    CONSTRAINT audit_command_sequence_chk
        CHECK (
            command_sequence IS NULL
            OR command_sequence >= 0
        )
);

CREATE INDEX audit_tenant_occurred_idx
    ON audit_logs (
        tenant_id,
        occurred_at DESC
    )
    WHERE tenant_id IS NOT NULL;

CREATE INDEX audit_actor_idx
    ON audit_logs (actor_user_id, occurred_at DESC)
    WHERE actor_user_id IS NOT NULL;

CREATE INDEX audit_resource_idx
    ON audit_logs (
        resource_type,
        resource_id,
        occurred_at DESC
    )
    WHERE resource_id IS NOT NULL;

CREATE INDEX audit_mission_idx
    ON audit_logs (mission_id, occurred_at DESC)
    WHERE mission_id IS NOT NULL;

CREATE INDEX audit_drone_idx
    ON audit_logs (drone_id, occurred_at DESC)
    WHERE drone_id IS NOT NULL;

CREATE INDEX audit_region_idx
    ON audit_logs (region_id, occurred_at DESC)
    WHERE region_id IS NOT NULL;

CREATE INDEX audit_request_idx
    ON audit_logs (request_id)
    WHERE request_id IS NOT NULL;

CREATE INDEX audit_correlation_idx
    ON audit_logs (correlation_id)
    WHERE correlation_id IS NOT NULL;

CREATE INDEX audit_command_idx
    ON audit_logs (command_id, command_sequence)
    WHERE command_id IS NOT NULL;

CREATE INDEX audit_occurred_idx
    ON audit_logs (occurred_at DESC);