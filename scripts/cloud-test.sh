#!/usr/bin/env bash
# Smoke/e2e test against the deployed stack (reads .local/cloud-url.txt). Exits non-zero on the first failed check.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$ROOT"
set -a; source .local/cloud-url.txt; set +a
check() { # name, python-expression over variable r (parsed JSON)
  local name="$1" expr="$2" body="$3"
  if python -c 'import json,sys; r=json.loads(sys.argv[1]); sys.exit(0 if eval(sys.argv[2]) else 1)' "$body" "$expr"; then echo "PASS $name"; else echo "FAIL $name: $body"; exit 1; fi
}
echo "# cloud smoke test, $(date -u +%Y-%m-%dT%H:%M:%SZ)"
check "search 'couch' ranks a sofa first with score, stock and price" \
  'r["data"]["search"][0]["name"].endswith("Sofa") and r["data"]["search"][0]["score"] > 0 and r["data"]["search"][0]["stock"] >= 0 and r["data"]["search"][0]["price"]["currency"] == "USD"' \
  "$(gql '{ search(q: "couch", limit: 3) { name score stock price { amount currency } } }' '{}')"
check "500 products are queryable (last id p0500)" 'r["data"]["product"]["id"] == "p0500"' \
  "$(gql '{ product(id: "p0500") { id name } }' '{}')"
check "pricing -> inventory gRPC: 'available' matches stock" \
  'r["data"]["product"]["available"] == (r["data"]["product"]["stock"] > 0)' \
  "$(gql '{ product(id: "p0001") { stock available } }' '{}')"
check "REST view returns the product" 'r["id"] == "p0001" and r["price"]["amount"] > 0' "$(curl -s "$REST_URL/products/p0001")"
check "REST view answers 404 for an unknown id" 'r["error"] == "product not found"' "$(curl -s "$REST_URL/products/nope")"
echo "all cloud checks passed"
