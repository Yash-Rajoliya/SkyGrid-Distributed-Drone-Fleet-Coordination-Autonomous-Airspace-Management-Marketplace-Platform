-- ============================================================
-- Cross-domain / operational indexes
-- ============================================================

CREATE INDEX IF NOT EXISTS users_active_tenant_idx
    ON users (tenant_id, user_id)
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS drones_available_for_assignment_idx
    ON drones (
        tenant_id,
        region_id,
        fleet_id,
        battery_percentage
    )
    WHERE status IN ('online', 'ready')
      AND current_mission_id IS NULL;

CREATE INDEX IF NOT EXISTS drones_autonomous_ready_idx
    ON drones (
        region_id,
        fleet_id,
        battery_percentage
    )
    WHERE status = 'ready'
      AND autonomy_capability IN (
          'semi_autonomous',
          'fully_autonomous'
      );

CREATE INDEX IF NOT EXISTS fleets_active_region_idx
    ON fleets (
        region_id,
        tenant_id,
        fleet_id
    )
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS pilots_active_idx
    ON pilots (
        tenant_id,
        pilot_id
    )
    WHERE status = 'active';


-- ============================================================
-- Mission orchestration
-- ============================================================

CREATE INDEX IF NOT EXISTS missions_assignment_queue_idx
    ON missions (
        region_id,
        priority DESC,
        requested_start_at,
        created_at
    )
    WHERE status IN (
        'created',
        'pending_assignment'
    );

CREATE INDEX IF NOT EXISTS missions_autonomous_active_idx
    ON missions (
        region_id,
        fleet_id,
        status,
        priority DESC
    )
    WHERE mode IN (
        'semi_autonomous',
        'fully_autonomous'
    )
    AND status IN (
        'assigned',
        'reserved',
        'planned',
        'ready',
        'started',
        'paused',
        'replanning',
        'emergency'
    );

CREATE INDEX IF NOT EXISTS missions_human_controlled_active_idx
    ON missions (
        region_id,
        pilot_id,
        status
    )
    WHERE mode = 'human_controlled'
    AND status IN (
        'assigned',
        'reserved',
        'ready',
        'started',
        'paused',
        'emergency'
    );

CREATE INDEX IF NOT EXISTS missions_emergency_idx
    ON missions (
        region_id,
        priority DESC,
        updated_at DESC
    )
    WHERE status = 'emergency';


-- ============================================================
-- Route planning / validation
-- ============================================================

CREATE INDEX IF NOT EXISTS routes_latest_mission_idx
    ON routes (
        mission_id,
        version DESC
    );

CREATE INDEX IF NOT EXISTS routes_validation_queue_idx
    ON routes (
        region_id,
        created_at
    )
    WHERE status IN (
        'generated',
        'validating'
    );


-- ============================================================
-- Airspace
-- ============================================================

CREATE INDEX IF NOT EXISTS airspace_active_effective_idx
    ON airspace_zones (
        region_id,
        effective_from,
        effective_until
    )
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS airspace_reservation_conflict_idx
    ON airspace_reservations (
        region_id,
        reserved_from,
        reserved_until,
        priority DESC
    )
    WHERE status IN (
        'confirmed',
        'active'
    );

CREATE INDEX IF NOT EXISTS airspace_reservation_mission_active_idx
    ON airspace_reservations (
        mission_id,
        status
    )
    WHERE status IN (
        'requested',
        'pending',
        'confirmed',
        'active'
    );


-- ============================================================
-- Marketplace
-- ============================================================

CREATE INDEX IF NOT EXISTS marketplace_published_region_idx
    ON marketplace_listings (
        region_id,
        listing_type,
        updated_at DESC
    )
    WHERE status = 'published';

CREATE INDEX IF NOT EXISTS marketplace_available_idx
    ON marketplace_listings (
        region_id,
        availability_start,
        availability_end
    )
    WHERE status IN (
        'published',
        'paused'
    );

CREATE INDEX IF NOT EXISTS marketplace_orders_buyer_status_idx
    ON marketplace_orders (
        buyer_tenant_id,
        status,
        created_at DESC
    );

CREATE INDEX IF NOT EXISTS marketplace_orders_seller_status_idx
    ON marketplace_orders (
        seller_tenant_id,
        status,
        created_at DESC
    );


-- ============================================================
-- Autonomy / safety
-- ============================================================

CREATE INDEX IF NOT EXISTS autonomy_active_policy_region_idx
    ON autonomy_policies (
        region_id,
        tenant_id,
        version DESC
    )
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS safety_active_policy_region_idx
    ON safety_policies (
        region_id,
        tenant_id,
        version DESC
    )
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS autonomy_policy_validity_idx
    ON autonomy_policies (
        region_id,
        valid_from,
        valid_until
    )
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS safety_policy_validity_idx
    ON safety_policies (
        region_id,
        valid_from,
        valid_until
    )
    WHERE status = 'active';


-- ============================================================
-- Incidents / operational response
-- ============================================================

CREATE INDEX IF NOT EXISTS incidents_open_critical_idx
    ON incidents (
        region_id,
        detected_at DESC
    )
    WHERE severity IN ('critical', 'high')
      AND status NOT IN ('resolved', 'closed');

CREATE INDEX IF NOT EXISTS incidents_safety_idx
    ON incidents (
        region_id,
        detected_at DESC
    )
    WHERE safety_violation = TRUE;

CREATE INDEX IF NOT EXISTS incidents_emergency_idx
    ON incidents (
        region_id,
        detected_at DESC
    )
    WHERE emergency = TRUE
      AND status NOT IN ('resolved', 'closed');


-- ============================================================
-- Audit / compliance
-- ============================================================

CREATE INDEX IF NOT EXISTS audit_security_actions_idx
    ON audit_logs (
        tenant_id,
        occurred_at DESC
    )
    WHERE action IN (
        'command.execute',
        'command.reject',
        'command.sign',
        'command.replay',
        'human.takeover',
        'human.resume',
        'autonomy.enable',
        'autonomy.disable',
        'safety.shutdown',
        'policy.activate',
        'policy.suspend',
        'permission.grant',
        'permission.revoke'
    );

CREATE INDEX IF NOT EXISTS audit_autonomy_actions_idx
    ON audit_logs (
        region_id,
        occurred_at DESC
    )
    WHERE actor_type = 'autonomy_engine';

CREATE INDEX IF NOT EXISTS audit_safety_actions_idx
    ON audit_logs (
        region_id,
        occurred_at DESC
    )
    WHERE actor_type = 'safety_engine';

CREATE INDEX IF NOT EXISTS audit_failed_actions_idx
    ON audit_logs (
        tenant_id,
        occurred_at DESC
    )
    WHERE outcome IN (
        'failure',
        'rejected',
        'denied',
        'error'
    );


-- ============================================================
-- JSONB indexes
-- ============================================================

CREATE INDEX IF NOT EXISTS tenants_metadata_gin_idx
    ON tenants USING GIN (metadata);

CREATE INDEX IF NOT EXISTS users_metadata_gin_idx
    ON users USING GIN (metadata);

CREATE INDEX IF NOT EXISTS drones_metadata_gin_idx
    ON drones USING GIN (metadata);

CREATE INDEX IF NOT EXISTS fleets_metadata_gin_idx
    ON fleets USING GIN (metadata);

CREATE INDEX IF NOT EXISTS missions_metadata_gin_idx
    ON missions USING GIN (metadata);

CREATE INDEX IF NOT EXISTS routes_constraints_gin_idx
    ON routes USING GIN (constraints_snapshot);

CREATE INDEX IF NOT EXISTS autonomy_policy_rules_gin_idx
    ON autonomy_policies USING GIN (allowed_actions);

CREATE INDEX IF NOT EXISTS safety_policy_rules_gin_idx
    ON safety_policies USING GIN (rules);

CREATE INDEX IF NOT EXISTS incidents_evidence_gin_idx
    ON incidents USING GIN (evidence);

CREATE INDEX IF NOT EXISTS audit_payload_gin_idx
    ON audit_logs USING GIN (payload);


-- ============================================================
-- Maintenance / statistics
-- ============================================================

ALTER TABLE drones
    SET (autovacuum_vacuum_scale_factor = 0.05);

ALTER TABLE missions
    SET (autovacuum_vacuum_scale_factor = 0.05);

ALTER TABLE airspace_reservations
    SET (autovacuum_vacuum_scale_factor = 0.03);

ALTER TABLE incidents
    SET (autovacuum_vacuum_scale_factor = 0.05);

ALTER TABLE audit_logs
    SET (autovacuum_vacuum_scale_factor = 0.02);