-- A login that can only read, for Cube (CUBEJS_DB_USER_* / CUBEJS_DS_MIDDLEWARE_USER_* in semantic/.env).
-- Run as a superuser once per server, in each database (luma, middleware_skill_ai), after replacing the password:
--   psql -h <host> -p <port> -U postgres -d luma -f semantic/readonly-role.sql
--   psql -h <host> -p <port> -U postgres -d middleware_skill_ai -f semantic/readonly-role.sql
-- The role is per server, so the second run only adds the grants of that database (CREATE ROLE is skipped).

DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'luma_cube_ro') THEN
    CREATE ROLE luma_cube_ro LOGIN PASSWORD 'CHANGE-ME' NOSUPERUSER NOCREATEDB NOCREATEROLE;
  END IF;
END $$;

ALTER ROLE luma_cube_ro SET default_transaction_read_only = on;
ALTER ROLE luma_cube_ro SET statement_timeout = '60s';

DO $$
BEGIN
  EXECUTE format('GRANT CONNECT ON DATABASE %I TO luma_cube_ro', current_database());
END $$;
GRANT USAGE ON SCHEMA public TO luma_cube_ro;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO luma_cube_ro;
-- tables created later by the services' migrations (as the user that runs them, here postgres)
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT SELECT ON TABLES TO luma_cube_ro;
