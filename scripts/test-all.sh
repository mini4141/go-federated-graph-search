#!/usr/bin/env bash
# Runs every local test layer. Reports go to $TEST_OUT (default proof/phase1-local/tests). Exits non-zero on any failure.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$ROOT"
OUT="${TEST_OUT:-proof/phase1-local/tests}"; mkdir -p "$OUT" .local
fail=0
run() { # name, command...   (output saved to $OUT/<name>.log)
  local name="$1"; shift
  echo "== $name"
  if "$@" >"$OUT/$name.log" 2>&1; then echo "ok   $name"; else echo "FAIL $name (see $OUT/$name.log)"; tail -20 "$OUT/$name.log"; fail=1; fi
}
junit() { go-junit-report -set-exit-code <"$1" >"$2"; }

run go-vet go vet ./...
go test -v ./... >"$OUT/go-unit.log" 2>&1 && echo "ok   go-unit" || { echo "FAIL go-unit"; fail=1; }
junit "$OUT/go-unit.log" "$OUT/junit-unit.xml" || true
# Testcontainers: Elasticsearch and PostgreSQL
go test -v -p 1 -tags integration -count=1 -timeout 15m ./services/... >"$OUT/go-integration.log" 2>&1 && echo "ok   go-integration" || { echo "FAIL go-integration"; tail -20 "$OUT/go-integration.log"; fail=1; }
junit "$OUT/go-integration.log" "$OUT/junit-integration.xml" || true

[ -d gateway/node_modules ] || (cd gateway && npm ci --no-audit --no-fund --loglevel=error)
run supergraph-composition node gateway/compose.mjs --check
run buf-lint buf lint
[ -x .local/lint/node_modules/.bin/spectral ] || npm install --prefix .local/lint --no-audit --no-fund --loglevel=error @stoplight/spectral-cli
run openapi-lint .local/lint/node_modules/.bin/spectral lint openapi/openapi.yaml --fail-severity=warn
run helm-lint bash scripts/helm-lint.sh
exit $fail
