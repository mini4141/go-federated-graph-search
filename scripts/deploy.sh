#!/usr/bin/env bash
# Deploy to Azure from this PC: Terraform, image push to ACR, Helm install, then wait for the public endpoints.
# Writes the start time to .local/cloud-start.txt and the public URLs to .local/cloud-url.txt.
source "$(dirname "${BASH_SOURCE[0]}")/cloud-lib.sh"
cd "$ROOT"
az_check
date -u +%Y-%m-%dT%H:%M:%SZ >"$ROOT/.local/cloud-start.txt"

# 1. infrastructure
tf init -input=false
# Some subscriptions refuse the smallest PostgreSQL SKU in a region: try the next one (each retry only creates what is missing).
applied=""
for sku in ${PG_SKUS:-GP_Standard_D2ds_v4 GP_Standard_D2s_v3 B_Standard_B1ms B_Standard_B2s}; do
  echo "terraform apply with PostgreSQL SKU $sku"
  # a server whose creation was refused is dropped asynchronously; wait so the next try does not collide with it
  while az postgres flexible-server list -g "$RG" --subscription "$SUB" --query "[?state=='Dropping'].name" -o tsv 2>/dev/null | grep -q .; do sleep 10; done
  if tf apply -auto-approve -input=false -var "subscription_id=$SUB" -var "pg_sku_name=$sku"; then applied=1; break; fi
done
[ -n "$applied" ] || { echo "terraform apply failed for every PostgreSQL SKU" >&2; exit 1; }
out() { tf output -raw "$1"; }
LOGIN="$(out acr_login_server)"; KV="$(out key_vault)"; AKS="$(out aks_name)"

# 2. images to ACR
ACR_PW="$(out acr_admin_password)"
echo "$ACR_PW" | docker login "$LOGIN" -u "$(out acr_admin_username)" --password-stdin
TAG="0.1.0-$(date -u +%H%M%S)"   # unique per deploy so nodes never reuse a cached image
for s in catalogue inventory pricing restview; do
  docker build -q --build-arg SERVICE=$s -t "$LOGIN/fedgraph/$s:$TAG" .
  docker push -q "$LOGIN/fedgraph/$s:$TAG"
done

# 3. cluster credentials and the database secret (read back from Key Vault)
az aks get-credentials --subscription "$SUB" -g "$RG" -n "$AKS" --file "$KUBECONFIG" --overwrite-existing >/dev/null
kubectl create secret generic fedgraph-db --dry-run=client -o yaml \
  --from-literal=DATABASE_URL="$(az keyvault secret show --subscription "$SUB" --vault-name "$KV" --name database-url --query value -o tsv)" | kubectl apply -f - >/dev/null
kubectl create secret docker-registry acr-pull --dry-run=client -o yaml --docker-server="$LOGIN" \
  --docker-username="$(out acr_admin_username)" --docker-password="$ACR_PW" | kubectl apply -f - >/dev/null

# 4. Helm (Elasticsearch runs as a pod, PostgreSQL is the managed server)
helm_prep
helm upgrade --install fg charts/fedgraph --wait --timeout 15m \
  --set image.registry="$LOGIN/fedgraph" --set image.tag="$TAG" --set imagePullSecret=acr-pull \
  --set postgres.enabled=false --set publicServiceType=LoadBalancer

# 5. public endpoints
ip() { for _ in $(seq 1 60); do v="$(kubectl get svc "$1" -o jsonpath='{.status.loadBalancer.ingress[0].ip}')"; [ -n "$v" ] && { echo "$v"; return; }; sleep 5; done; return 1; }
ROUTER_IP="$(ip router)"; REST_IP="$(ip restview)"
printf 'ROUTER_URL=http://%s:4000/\nREST_URL=http://%s\n' "$ROUTER_IP" "$REST_IP" >"$ROOT/.local/cloud-url.txt"
wait_http "http://$REST_IP/products/p0001" 120
echo "deployed: router http://$ROUTER_IP:4000  REST view http://$REST_IP"
