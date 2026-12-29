#!/bin/sh
set -eu
# Use only the running local Compose project, never a supplied database URL.
unset COMPOSE_FILE
docker compose -f compose.yaml exec -T web sh -ec 'test "$APP_ENV" = local' || {
    echo 'Start the local app with npm run dev first.' >&2
    exit 1
}
docker compose -f compose.yaml exec -T db psql -X -U hense -d hense -v ON_ERROR_STOP=1 -1 < scripts/seed.sql
