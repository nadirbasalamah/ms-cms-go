#!/bin/sh
set -eu

psql \
  --username "$POSTGRES_USER" \
  --dbname "$POSTGRES_DB" \
  --set=db_name="$DB_NAME" \
  --set=ON_ERROR_STOP=1 <<'SQL'
SELECT format('CREATE DATABASE %I', :'db_name')
WHERE NOT EXISTS (
    SELECT FROM pg_database WHERE datname = :'db_name'
)
\gexec
SQL
