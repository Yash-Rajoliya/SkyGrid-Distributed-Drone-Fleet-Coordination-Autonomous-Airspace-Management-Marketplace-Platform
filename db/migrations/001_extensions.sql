-- Enable required PostgreSQL extensions.
-- This migration must run before all subsequent migrations.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- Schema used for database-owned helper functions.
CREATE SCHEMA IF NOT EXISTS platform;

-- Generic updated_at trigger function.
CREATE OR REPLACE FUNCTION platform.set_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;

-- UUID generator wrapper.
CREATE OR REPLACE FUNCTION platform.generate_uuid()
RETURNS UUID
LANGUAGE sql
VOLATILE
AS $$
    SELECT gen_random_uuid();
$$;

COMMENT ON SCHEMA platform IS
    'Database-owned functions and shared PostgreSQL primitives for the drone platform.';