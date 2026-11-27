-- migrations/init.sql
CREATE SCHEMA IF NOT EXISTS frogshort;
CREATE EXTENSION IF NOT EXISTS "pg_uuidv7" WITH SCHEMA frogshort;

DO $$
DECLARE
  ext_schema TEXT;
BEGIN
  SELECT n.nspname INTO ext_schema
  FROM pg_extension e
  JOIN pg_namespace n ON n.oid = e.extnamespace
  WHERE e.extname = 'pg_uuidv7';

  IF ext_schema IS NOT NULL AND ext_schema <> 'frogshort' THEN
    EXECUTE format('SET search_path TO frogshort, %I, public', ext_schema);
  ELSE
    SET search_path TO frogshort, public;
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS frogshort.urls (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
  code TEXT UNIQUE NOT NULL,
  long_url TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ
);