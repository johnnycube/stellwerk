#!/usr/bin/env bash
# Starts deploy/docker-compose.yaml the way its first lines say, with a new
# volume, and checks that a message arrives at an ntfy server of its own, and
# that it does not start without a password for the UI.
# Needs docker and curl. Removes everything it made.
set -euo pipefail

# renovate: datasource=docker depName=binwiederhier/ntfy
ntfy=binwiederhier/ntfy:v2.26.0
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
project=stellwerk-compose-test-$$
export COMPOSE_PROJECT_NAME=$project

compose() { docker compose -f "$tmp/deploy/docker-compose.yaml" -f "$tmp/test.yaml" "$@"; }
cleanup() {
  local rc=$?
  [ $rc = 0 ] || compose logs || true
  compose down -v --rmi local >/dev/null 2>&1 || true
  rm -rf "$tmp"
  exit $rc
}
trap cleanup EXIT

# A copy, so that a .env next to the original stays as it is.
cp -r "$root/deploy" "$tmp/deploy"
cat > "$tmp/test.yaml" <<YAML
services:
  stellwerk:
    build: { context: "$root" }
    environment: { STELLWERK_TARGETS__PUSH__SETTINGS__URL: "http://ntfy" }
    ports: !override ["127.0.0.1::8080", "127.0.0.1::8081"]
  ntfy:
    image: $ntfy
    command: serve
    ports: ["127.0.0.1::80"]
YAML

cd "$tmp/deploy"
# The commands of docker-compose.yaml itself, so that they are tested too.
sed -n 's/^#   \(printf .*\)$/\1/p' docker-compose.yaml > make-env.sh
[ -s make-env.sh ] || { echo "docker-compose.yaml no longer says how to make .env" >&2; exit 1; }
# An .env of one's own, from before the UI was open on the port of the container.
echo 'TOKEN=x' > .env
if out=$(compose config 2>&1) || ! grep -q STELLWERK_UI__PASSWORD <<<"$out"; then
  echo "the UI may start without a password: $out" >&2
  exit 1
fi
bash make-env.sh
set -a
# shellcheck source=/dev/null
. ./.env
set +a

url() { echo "http://$(compose port "$1" "$2" 2>/dev/null)"; }
wait_for() { # service port path
  for _ in $(seq 60); do
    curl -fsS -m 2 -o /dev/null "$(url "$1" "$2")$3" 2>/dev/null && return
    sleep 0.5
  done
  echo "$1 does not answer" >&2
  return 1
}
deliver() {
  wait_for stellwerk 8080 /readyz
  wait_for ntfy 80 /v1/health
  curl -fsS -H "Authorization: Bearer $TOKEN" -d "{\"message\":\"$1\"}" "$(url stellwerk 8080)/in/app"
  curl -fsS "$(url ntfy 80)/$TOPIC/json?poll=1" | grep -F "$1" >/dev/null
  echo "ok: $1"
}

compose up -d --build
deliver "a new volume"
compose up -d --force-recreate stellwerk
deliver "the same volume again"
[ "$(curl -s -o /dev/null -w '%{http_code}' "$(url stellwerk 8081)/")" = 401 ] || { echo "the UI asks for no password" >&2; exit 1; }
