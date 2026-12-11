#!/usr/bin/env bash
# Build the services and start the full local stack with Docker Compose (data is seeded on start).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$ROOT"
docker compose up -d --build
wait_http "$REST_URL/products/p0001" 120
echo "stack is up: router $ROUTER_URL, REST view $REST_URL, Elasticsearch $ES_URL"
