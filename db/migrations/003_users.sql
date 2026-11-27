CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    external_subject VARCHAR(255),
    email VARCHAR(320) NOT NULL,
    display_name VARCHAR(200),

    status VARCHAR(30) NOT NULL DEFAULT 'active',

    mfa_required BOOLEAN NOT NULL DEFAULT TRUE,

    last_authenticated_at TIMESTAMPTZ,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT users_status_chk
        CHECK (
            status IN (
                'pending',
                'active',
                'suspended',
                'disabled'
            )
        )
);

CREATE UNIQUE INDEX users_tenant_email_uq
    ON users (tenant_id, LOWER(email));

CREATE UNIQUE INDEX users_external_subject_uq
    ON users (external_subject)
    WHERE external_subject IS NOT NULL;

CREATE INDEX users_tenant_status_idx
    ON users (tenant_id, status);

CREATE TRIGGER users_set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();


CREATE TABLE user_roles (
    user_id UUID NOT NULL
        REFERENCES users(user_id)
        ON DELETE CASCADE,

    role VARCHAR(64) NOT NULL,

    scope_type VARCHAR(40) NOT NULL DEFAULT 'tenant',
    scope_id UUID,

    granted_by UUID
        REFERENCES users(user_id)
        ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (user_id, role, scope_type, scope_id),

    CONSTRAINT user_roles_scope_chk
        CHECK (
            scope_type IN (
                'platform',
                'tenant',
                'fleet',
                'mission',
                'region'
            )
        )
);

CREATE INDEX user_roles_scope_idx
    ON user_roles (scope_type, scope_id);

CREATE INDEX user_roles_role_idx
    ON user_roles (role);