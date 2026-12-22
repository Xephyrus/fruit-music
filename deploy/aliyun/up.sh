#!/usr/bin/env bash
# Start/update Fruit Music on the ECS. The image must already be loaded:
#   cd /opt/fruit-music && sudo bash deploy/aliyun/up.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "${ROOT}"

if [[ ! -f .env.docker ]]; then
  echo "Missing .env.docker — copy deploy/aliyun/env.docker.example and edit it." >&2
  exit 1
fi

if ! docker network inspect nexus-forum_default >/dev/null 2>&1; then
  echo "Missing shared gateway network nexus-forum_default (Nexus Forum stack)." >&2
  exit 1
fi

COMPOSE=(docker compose -f deploy/aliyun/docker-compose.yml --env-file .env.docker)
echo "==> Starting fruit-music-api (no host port; no on-server build)"
"${COMPOSE[@]}" up -d --no-build --wait --wait-timeout 90
"${COMPOSE[@]}" ps

echo "==> Container health http://127.0.0.1:3080/health"
docker exec fruit-music-api wget -qO- http://127.0.0.1:3080/health
echo

GATEWAY="${FRUIT_MUSIC_PUBLIC_ORIGIN:-https://120.79.224.130}"
echo "==> Shared HTTPS gateway ${GATEWAY}/fruit-music/health"
for _ in $(seq 1 15); do
  if curl -fsS --max-time 8 "${GATEWAY}/fruit-music/health"; then
    echo
    echo "OK — Fruit Music backend is healthy."
    exit 0
  fi
  sleep 2
done

echo "Gateway health check failed — verify the Caddy /fruit-music/* route." >&2
exit 1
