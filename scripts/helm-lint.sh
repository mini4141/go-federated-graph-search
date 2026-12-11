#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$ROOT"
helm_prep
helm lint charts/fedgraph
helm template fg charts/fedgraph >/dev/null && echo "helm template (local values) ok"
helm template fg charts/fedgraph --set postgres.enabled=false --set publicServiceType=LoadBalancer >/dev/null && echo "helm template (cloud values) ok"
