#!/usr/bin/env bash
# Runs the Helm chart once on a throwaway kind cluster (PostgreSQL pod as the local stand-in), proves it serves, then deletes the cluster.
# Needs the images from dev-up.sh. Usage: kind-demo.sh [log-dir]
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$ROOT"
LOG="${1:-proof/phase1-local/logs}"; mkdir -p "$LOG"
CLUSTER=fedgraph
cleanup() { if [ -n "${PF:-}" ]; then kill "$PF" 2>/dev/null || true; fi; kind delete cluster --name "$CLUSTER" >/dev/null 2>&1 || true; }
trap cleanup EXIT
{
  kind create cluster --name "$CLUSTER" --wait 120s
  kind load docker-image --name "$CLUSTER" fedgraph/catalogue:dev fedgraph/inventory:dev fedgraph/pricing:dev fedgraph/restview:dev
  helm_prep
  helm upgrade --install fg charts/fedgraph --set image.pullPolicy=Never
  kubectl rollout status deploy --timeout=420s
  kubectl get pods -o wide
  kubectl port-forward svc/router 14000:4000 >/dev/null 2>&1 & PF=$!
  echo "--- federated query on kind"
  for _ in $(seq 1 30); do
    out="$(GQL_URL=http://localhost:14000/ gql '{ search(q: "couch", limit: 2) { id name score stock price { amount currency } available } }' '{}' 2>/dev/null || true)"
    case "$out" in *'"data"'*) break ;; esac; sleep 3
  done
  echo "$out"
  echo
} 2>&1 | grep -v '^{"timestamp' | tee "$LOG/kind-helm.txt"
test "${PIPESTATUS[0]}" -eq 0
