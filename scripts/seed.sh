#!/usr/bin/env bash
# The services load the 500 demo products on start (idempotent). This waits for them and prints the counts.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$ROOT"
wait_http "$REST_URL/products/p0500" 120
echo "Elasticsearch documents: $(curl -s "$ES_URL/products/_count" | python -c 'import json,sys; print(json.load(sys.stdin)["count"])')"
echo "stock rows in PostgreSQL: $(docker compose exec -T postgres psql -U fedgraph -d fedgraph -tAc 'select count(*) from stock')"
echo "price rows in PostgreSQL: $(docker compose exec -T postgres psql -U fedgraph -d fedgraph -tAc 'select count(*) from price')"
