CREATE TABLE autonomy_policies (
    autonomy_policy_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    region_id VARCHAR(64) NOT NULL,

    name VARCHAR(200) NOT NULL,

    description TEXT,

    status VARCHAR(40) NOT NULL DEFAULT 'draft',

    version BIGINT NOT NULL DEFAULT 1,

    allowed_modes JSONB NOT NULL DEFAULT
        '["semi_autonomous"]'::jsonb,

    allowed_actions JSONB NOT NULL DEFAULT '[]'::jsonb,

    restricted_actions JSONB NOT NULL DEFAULT '[]'::jsonb,

    decision_thresholds JSONB NOT NULL DEFAULT '{}'::jsonb,

    escalation_rules JSONB NOT NULL DEFAULT '{}'::jsonb,

    human_intervention_required BOOLEAN NOT NULL DEFAULT TRUE,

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

    CONSTRAINT autonomy_policy_status_chk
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

    CONSTRAINT autonomy_policy_period_chk
        CHECK (
            valid_until IS NULL
            OR valid_from IS NULL
            OR valid_until > valid_from
        ),

    CONSTRAINT autonomy_policy_approval_chk
        CHECK (
            status NOT IN ('approved', 'active')
            OR approved_by IS NOT NULL
        )
);

CREATE UNIQUE INDEX autonomy_policy_tenant_name_version_uq
    ON autonomy_policies (
        tenant_id,
        LOWER(name),
        version
    );

CREATE UNIQUE INDEX autonomy_policy_single_active_uq
    ON autonomy_policies (
        tenant_id,
        region_id,
        LOWER(name)
    )
    WHERE status = 'active';

CREATE INDEX autonomy_policy_region_status_idx
    ON autonomy_policies (region_id, status);

CREATE INDEX autonomy_policy_active_idx
    ON autonomy_policies (
        tenant_id,
        region_id,
        status
    )
    WHERE status = 'active';

CREATE TRIGGER autonomy_policies_set_updated_at
BEFORE UPDATE ON autonomy_policies
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();

-- Attach missions.autonomy_policy_id foreign key now that autonomy_policies exists.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'missions_autonomy_policy_fk'
          AND conrelid = 'missions'::regclass
    ) THEN
        ALTER TABLE missions
            ADD CONSTRAINT missions_autonomy_policy_fk
            FOREIGN KEY (autonomy_policy_id)
            REFERENCES autonomy_policies(autonomy_policy_id)
            ON DELETE SET NULL;
    END IF;
END
$$;