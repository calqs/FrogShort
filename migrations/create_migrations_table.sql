-- migrations/create_migrations_table.sql
CREATE SCHEMA IF NOT EXISTS frogshort;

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

CREATE TABLE IF NOT EXISTS frogshort.schema_migrations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    filename varchar(255) NOT NULL UNIQUE,
    applied_at TIMESTAMP DEFAULT now()
);