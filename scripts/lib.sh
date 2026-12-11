#!/usr/bin/env bash
# Shared helpers. Source from other scripts.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export ROOT
export PATH="$PATH:$HOME/go/bin"
ROUTER_URL="${ROUTER_URL:-http://localhost:4000/}"
REST_URL="${REST_URL:-http://localhost:8081}"
ES_URL="${ES_URL:-http://localhost:9200}"
wait_http() { # url, tries (2 s apart)
  for _ in $(seq 1 "${2:-60}"); do curl -sf "$1" >/dev/null && return 0; sleep 2; done
  echo "timeout waiting for $1" >&2; return 1
}
# POST a GraphQL document (and optional JSON variables) to the router. Extra args go to curl.
gql() { # query [variables-json] [curl args...]
  local q="$1" v="${2:-{\}}"; shift 2 2>/dev/null || shift $#
  curl -sS "${GQL_URL:-$ROUTER_URL}" -H 'content-type: application/json' "$@" \
    -d "$(python -c 'import json,sys; print(json.dumps({"query": sys.argv[1], "variables": json.loads(sys.argv[2])}))' "$q" "$v")"
}
# Copy the files the chart cannot read from outside its directory.
helm_prep() {
  mkdir -p "$ROOT/charts/fedgraph/files"
  cp "$ROOT/supergraph.graphql" "$ROOT/gateway/router.yaml" "$ROOT/config/synonyms.txt" "$ROOT/charts/fedgraph/files/"
}
