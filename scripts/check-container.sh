#!/bin/sh
set -eu
export COMPOSE_PROJECT_NAME="helpdesk-smoke-$$"
export HELPDESK_PORT=${HELPDESK_PORT:-18081}
trap 'docker compose down --volumes' EXIT
docker compose up --build -d app
base="http://127.0.0.1:$HELPDESK_PORT"
i=0
until curl -fsS "$base/healthz" >/dev/null 2>&1; do
  i=$((i+1))
  test "$i" -lt 30
  sleep 1
done
BASE_URL="$base" sh tests/smoke.sh
