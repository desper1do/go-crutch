#!/bin/bash
set -euo pipefail

sql=(psql -X --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --set ON_ERROR_STOP=1)

"${sql[@]}" <<'SQL'
REVOKE ALL ON DATABASE :"DBNAME" FROM PUBLIC;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
SQL

for service in catalog cart orders loyalty; do
  app="${service}_app"
  owner="${service}_migrator"
  password="${service^^}_DB_PASSWORD"
  migration_password="${service^^}_MIGRATOR_PASSWORD"
  export APP_PASSWORD="${!password:?}" MIGRATION_PASSWORD="${!migration_password:?}"
  "${sql[@]}" -v schema="$service" -v app="$app" -v owner="$owner" <<'SQL'
\getenv app_password APP_PASSWORD
\getenv migration_password MIGRATION_PASSWORD
BEGIN;
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', :'app', :'app_password')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'app')\gexec
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', :'owner', :'migration_password')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'owner')\gexec
CREATE SCHEMA IF NOT EXISTS :"schema" AUTHORIZATION :"owner";
REVOKE ALL ON SCHEMA :"schema" FROM PUBLIC;
GRANT CONNECT ON DATABASE :"DBNAME" TO :"owner", :"app";
GRANT USAGE ON SCHEMA :"schema" TO :"app";
ALTER ROLE :"owner" IN DATABASE :"DBNAME" SET search_path = :"schema";
ALTER ROLE :"app" IN DATABASE :"DBNAME" SET search_path = :"schema";
ALTER DEFAULT PRIVILEGES FOR ROLE :"owner" IN SCHEMA :"schema" GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO :"app";
ALTER DEFAULT PRIVILEGES FOR ROLE :"owner" IN SCHEMA :"schema" REVOKE SELECT, UPDATE ON SEQUENCES FROM :"app";
ALTER DEFAULT PRIVILEGES FOR ROLE :"owner" IN SCHEMA :"schema" GRANT USAGE ON SEQUENCES TO :"app";
COMMIT;
SQL
done
