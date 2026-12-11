#!/usr/bin/env bash
# Shared cloud helpers (Azure). Source after lib.sh.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
RG=rg-go-federated-graph-search
LOCATION=southeastasia
mkdir -p "$ROOT/.local"
export KUBECONFIG="$ROOT/.local/kubeconfig"
export TF_DATA_DIR="$ROOT/.local/tfdata"
export AZURE_CORE_ONLY_SHOW_ERRORS=1
az_check() {
  SUB="$(az account show --query id -o tsv 2>/dev/null)" || { echo "az login is required (az account show failed)" >&2; return 1; }
  [ -n "$SUB" ] || { echo "no subscription selected" >&2; return 1; }
  export ARM_SUBSCRIPTION_ID="$SUB"
}
tf() { (cd "$ROOT/infra" && terraform "$@"); }
