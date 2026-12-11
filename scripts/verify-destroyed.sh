#!/usr/bin/env bash
# Exits non-zero if anything billable from this project is still in the subscription.
source "$(dirname "${BASH_SOURCE[0]}")/cloud-lib.sh"
az_check
fail=0
chk() { echo "$1"; }
if [ "$(az group exists -n "$RG" --subscription "$SUB")" = "true" ]; then chk "FAIL resource group $RG still exists"; fail=1; else chk "ok   resource group $RG does not exist"; fi
for type in "Microsoft.ContainerService/managedClusters:AKS" "Microsoft.DBforPostgreSQL/flexibleServers:PostgreSQL" \
            "Microsoft.ContainerRegistry/registries:Container Registry" "Microsoft.Network/publicIPAddresses:Public IP"; do
  rt="${type%%:*}"; label="${type##*:}"
  ids="$(az resource list --subscription "$SUB" --resource-type "$rt" --query "[?tags.Project=='go-federated-graph-search'].id" -o tsv 2>/dev/null)"
  live=""
  for id in $ids; do az resource show --ids "$id" >/dev/null 2>&1 && live="$live $id"; done   # tag index can lag: confirm with a direct call
  if [ -n "$live" ]; then chk "FAIL $label still present:$live"; fail=1; else chk "ok   no $label tagged Project=go-federated-graph-search"; fi
done
left="$(az resource list --subscription "$SUB" --tag Project=go-federated-graph-search --query '[].id' -o tsv 2>/dev/null | while read -r id; do [ -n "$id" ] && az resource show --ids "$id" >/dev/null 2>&1 && echo "$id"; done)"
if [ -n "$left" ]; then chk "FAIL tagged resources remain: $left"; fail=1; else chk "ok   no resource tagged Project=go-federated-graph-search"; fi
dkv="$(az keyvault list-deleted --subscription "$SUB" --query "[?tags.Project=='go-federated-graph-search'].name" -o tsv 2>/dev/null)"
if [ -n "$dkv" ]; then chk "WARN soft-deleted Key Vault(s) (not billed): $dkv"; fi
exit $fail
