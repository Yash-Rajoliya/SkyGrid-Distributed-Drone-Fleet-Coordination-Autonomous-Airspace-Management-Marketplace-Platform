CREATE TABLE marketplace_listings (
    listing_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    fleet_id UUID
        REFERENCES fleets(fleet_id)
        ON DELETE SET NULL,

    drone_id UUID
        REFERENCES drones(drone_id)
        ON DELETE SET NULL,

    listing_type VARCHAR(40) NOT NULL,

    status VARCHAR(40) NOT NULL DEFAULT 'draft',

    title VARCHAR(240) NOT NULL,
    description TEXT,

    region_id VARCHAR(64) NOT NULL,

    service_area GEOGRAPHY(POLYGON, 4326),

    pricing_model VARCHAR(40) NOT NULL,

    base_price NUMERIC(18, 6),
    currency CHAR(3) NOT NULL DEFAULT 'USD',

    availability_start TIMESTAMPTZ,
    availability_end TIMESTAMPTZ,

    capabilities JSONB NOT NULL DEFAULT '{}'::jsonb,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT marketplace_listing_type_chk
        CHECK (
            listing_type IN (
                'drone',
                'fleet',
                'mission_service',
                'airspace_capacity',
                'pilot_service'
            )
        ),

    CONSTRAINT marketplace_listing_status_chk
        CHECK (
            status IN (
                'draft',
                'published',
                'paused',
                'reserved',
                'completed',
                'cancelled',
                'expired'
            )
        ),

    CONSTRAINT marketplace_pricing_model_chk
        CHECK (
            pricing_model IN (
                'fixed',
                'per_hour',
                'per_km',
                'per_mission',
                'auction',
                'dynamic'
            )
        ),

    CONSTRAINT marketplace_price_chk
        CHECK (
            base_price IS NULL
            OR base_price >= 0
        ),

    CONSTRAINT marketplace_availability_chk
        CHECK (
            availability_end IS NULL
            OR availability_start IS NULL
            OR availability_end > availability_start
        )
);

CREATE INDEX marketplace_tenant_status_idx
    ON marketplace_listings (tenant_id, status);

CREATE INDEX marketplace_region_status_idx
    ON marketplace_listings (region_id, status);

CREATE INDEX marketplace_drone_idx
    ON marketplace_listings (drone_id);

CREATE INDEX marketplace_fleet_idx
    ON marketplace_listings (fleet_id);

CREATE INDEX marketplace_service_area_gist_idx
    ON marketplace_listings USING GIST (service_area);


CREATE TABLE marketplace_orders (
    order_id UUID PRIMARY KEY DEFAULT platform.generate_uuid(),

    listing_id UUID NOT NULL
        REFERENCES marketplace_listings(listing_id)
        ON DELETE RESTRICT,

    buyer_tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    seller_tenant_id UUID NOT NULL
        REFERENCES tenants(tenant_id)
        ON DELETE RESTRICT,

    mission_id UUID
        REFERENCES missions(mission_id)
        ON DELETE SET NULL,

    status VARCHAR(40) NOT NULL DEFAULT 'created',

    amount NUMERIC(18, 6) NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'USD',

    idempotency_key VARCHAR(255) NOT NULL,

    payment_reference VARCHAR(255),

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT marketplace_order_status_chk
        CHECK (
            status IN (
                'created',
                'pending',
                'confirmed',
                'fulfilled',
                'cancelled',
                'failed',
                'refunded'
            )
        ),

    CONSTRAINT marketplace_order_amount_chk
        CHECK (amount >= 0),

    CONSTRAINT marketplace_order_tenants_chk
        CHECK (buyer_tenant_id <> seller_tenant_id)
);

CREATE UNIQUE INDEX marketplace_orders_idempotency_uq
    ON marketplace_orders (buyer_tenant_id, idempotency_key);

CREATE INDEX marketplace_orders_listing_idx
    ON marketplace_orders (listing_id);

CREATE INDEX marketplace_orders_mission_idx
    ON marketplace_orders (mission_id);

CREATE INDEX marketplace_orders_status_idx
    ON marketplace_orders (status);

CREATE TRIGGER marketplace_listings_set_updated_at
BEFORE UPDATE ON marketplace_listings
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();

CREATE TRIGGER marketplace_orders_set_updated_at
BEFORE UPDATE ON marketplace_orders
FOR EACH ROW
EXECUTE FUNCTION platform.set_updated_at();