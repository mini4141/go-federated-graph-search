#!/usr/bin/env bash
# Capture proof for a phase. Usage: capture-proof.sh phase1 | phase2
# phase1 builds and starts the local stack, drives every feature, runs all tests, renders the screenshots and tears everything down.
# phase2 runs against the deployed cloud stack (after scripts/deploy.sh, before scripts/destroy.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
source "$(dirname "${BASH_SOURCE[0]}")/query-lib.sh"
cd "$ROOT"
phase="${1:?usage: capture-proof.sh phase1|phase2}"
shot() { node scripts/capture.mjs text "$1" "$2" "$3"; }

case "$phase" in
  phase1)
    P=proof/phase1-local; mkdir -p "$P"/{screenshots,logs,tests} .local
    bash scripts/dev-up.sh 2>&1 | tee "$P/logs/dev-up.txt"
    bash scripts/seed.sh 2>&1 | tee "$P/logs/seed.txt"
    q_headline 2>&1 | tee "$P/logs/federated-query.txt"
    q_plan 2>&1 | tee "$P/logs/query-plan.txt"
    q_es 2>&1 | tee "$P/logs/es-query.txt"
    {
      echo "# pricing asks inventory over gRPC (pricing field 'available'), and the same RPC called directly with grpcurl"
      grpcurl -plaintext -import-path proto -proto inventory/v1/inventory.proto -d '{"product_id":"p0001"}' localhost:9090 inventory.v1.InventoryService/Availability
      echo "# inventory service log lines show the Postgres-backed answers"
      docker compose logs inventory 2>/dev/null | grep -E 'listening' | sed -E 's/^[^{]*//' | head -3
    } 2>&1 | tee "$P/logs/grpc-call.txt"
    q_rest 2>&1 | tee "$P/logs/rest-view.txt"
    TEST_OUT="$P/tests" bash scripts/test-all.sh 2>&1 | tee "$P/logs/test-all.txt"
    { grep -hE '^(ok|FAIL|--- )' "$P/tests/go-unit.log"; echo; grep -hE '^(ok|FAIL|--- )' "$P/tests/go-integration.log"; } >"$P/logs/tests-go.txt"
    cp "$P/tests/openapi-lint.log" "$P/logs/openapi-lint.txt"
    cp "$P/tests/helm-lint.log" "$P/logs/helm-lint.txt"
    cp "$P/tests/supergraph-composition.log" "$P/logs/supergraph-composition.txt"
    cp "$P/tests/buf-lint.log" "$P/logs/buf-lint.txt"
    bash scripts/kind-demo.sh "$P/logs"
    shot "$P/logs/federated-query.txt" "$P/screenshots/01-graphql.png" "One federated GraphQL query across three subgraphs"
    node scripts/capture.mjs url "https://github.com/mini4141/go-federated-graph-search/actions" "$P/screenshots/02-ci.png"
    shot "$P/logs/query-plan.txt" "$P/screenshots/03-query-plan.png" "Gateway query plan"
    shot "$P/logs/es-query.txt" "$P/screenshots/04-search-synonym.png" "Ranked Elasticsearch search with a synonym"
    shot "$P/logs/rest-view.txt" "$P/screenshots/05-rest-openapi.png" "REST view equals the graph"
    shot "$P/logs/kind-helm.txt" "$P/screenshots/06-kind-helm.png" "Helm chart on kind"
    bash scripts/dev-down.sh
    ;;
  phase2)
    P=proof/phase2-cloud; mkdir -p "$P"/{screenshots,logs,tests}
    source scripts/cloud-lib.sh; az_check
    set -a; source .local/cloud-url.txt; set +a
    redact() { sed -E "s/$SUB/<SUBSCRIPTION_ID>/g; s/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/<ID>/g; s/[0-9]{1,3}\\.[0-9]{1,3}\\.[0-9]{1,3}\\.[0-9]{1,3}/<IP>/g; s/(password|key|secret)[^ ,]*/\\1<REDACTED>/Ig"; }
    { az resource list -g "$RG" --subscription "$SUB" --query '[].{name:name,type:type,location:location}' -o table; echo; tf output; } 2>&1 | redact >"$P/resources.txt"
    { kubectl get nodes -o wide; echo; kubectl get pods,svc -o wide; echo; helm list; } 2>&1 | redact >"$P/logs/cloud-pods.txt"
    az aks show -g "$RG" --subscription "$SUB" -n "$(tf output -raw aks_name)" --query '{name:name,version:kubernetesVersion,vmSize:agentPoolProfiles[0].vmSize,nodes:agentPoolProfiles[0].count,state:powerState.code}' -o yaml 2>&1 | redact >"$P/logs/aks.txt"
    # Elasticsearch has no public endpoint: reach it through a port-forward for the search proof
    kubectl port-forward svc/elasticsearch 19200:9200 >/dev/null 2>&1 & PF=$!
    trap 'kill $PF 2>/dev/null || true' EXIT
    export ES_URL=http://localhost:19200; wait_http "$ES_URL/products/_count" 30
    { q_headline; echo; q_plan; echo; q_es; echo; q_rest; } 2>&1 | redact | tee "$P/logs/cloud-query.txt"
    shot "$P/logs/cloud-query.txt" "$P/screenshots/01-cloud-graphql.png" "Cloud (AKS): federated query, query plan, search and REST view"
    shot "$P/logs/cloud-pods.txt" "$P/screenshots/02-cloud-pods.png" "Cloud (AKS): nodes, pods and services"
    ;;
esac
