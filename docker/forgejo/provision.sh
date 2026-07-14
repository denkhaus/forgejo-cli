#!/usr/bin/env bash
# Provision the ephemeral Forgejo integration-test instance:
#   1. wait for readiness (host-side /api/healthz poll — authoritative),
#   2. create an admin user + an all-scopes access token,
#   3. write build/itest.env (FORGEJO_URL/TOKEN/OWNER) for `forgejo-test`.
#
# Designed for a freshly-started container (data is wiped on `down -v`), so the
# admin user never pre-exists within one up->down cycle. To re-provision, run
# `just forgejo-down` then `just forgejo-up` first.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
COMPOSE_FILE="${ROOT}/docker/forgejo/docker-compose.yml"
FORGEJO_PORT="${FORGEJO_PORT:-3000}"
FORGEJO_USER="${FORGEJO_USER:-root}"
FORGEJO_PASSWORD="${FORGEJO_PASSWORD:-changeme123}"
CONF=/data/gitea/conf/app.ini
URL="http://127.0.0.1:${FORGEJO_PORT}"
ENV_FILE="${ROOT}/build/itest.env"

echo "→ waiting for Forgejo at ${URL}/api/healthz ..."
until curl -fsS "${URL}/api/healthz" >/dev/null 2>&1; do
  sleep 1
done
echo "✓ Forgejo is healthy"

# Create the admin user together with an all-scopes token (proven pattern from
# ../forgejo-sdk/Makefile). `--access-token` prints a second line containing the
# bare token, which we extract.
TOKEN_NAME="ci-$(date +%s)"
echo "→ creating admin user '${FORGEJO_USER}' + access token ..."
TOKEN="$(
  docker compose -f "${COMPOSE_FILE}" exec -T --user git forgejo forgejo admin user create \
    --username="${FORGEJO_USER}" \
    --password="${FORGEJO_PASSWORD}" \
    --email="${FORGEJO_USER}@example.com" \
    --admin \
    --must-change-password=false \
    --access-token \
    --access-token-name="${TOKEN_NAME}" \
    --access-token-scopes=all \
    -c "${CONF}" \
    | sed -n 's/^Access token was successfully created\.\.\. //p' \
    | tr -d '[:space:]'
)"

if [ -z "${TOKEN}" ]; then
  echo "ERROR: no token captured — the admin user likely already exists." >&2
  echo "       Run 'just forgejo-down' then 'just forgejo-up' to reset, then re-provision." >&2
  exit 1
fi

mkdir -p "$(dirname "${ENV_FILE}")"
{
  echo "FORGEJO_URL=${URL}"
  echo "FORGEJO_TOKEN=${TOKEN}"
  echo "FORGEJO_OWNER=${FORGEJO_USER}"
} > "${ENV_FILE}"
chmod 600 "${ENV_FILE}"

echo "✓ provisioned -> ${ENV_FILE} (owner=${FORGEJO_USER})"
