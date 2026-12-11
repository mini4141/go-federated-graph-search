# Proof index

Every artifact is captured by `scripts/capture-proof.sh` (local) or by the cloud scripts, not by hand. Account ids, keys and IP addresses are redacted.

## Phase 1: local (Docker Compose, kind)

| File | What it proves |
|---|---|
| `phase1-local/screenshots/01-graphql.png` | one federated query returns search score, stock and price from three subgraphs |
| `phase1-local/screenshots/02-ci.png` | GitHub Actions run on `main` is green |
| `phase1-local/screenshots/03-query-plan.png` | the gateway plans one catalogue fetch, then inventory and pricing in parallel |
| `phase1-local/screenshots/04-search-synonym.png` | a synonym query ("couch") ranks sofas first in Elasticsearch |
| `phase1-local/screenshots/05-rest-openapi.png` | the REST view returns the same data as the graph |
| `phase1-local/screenshots/06-kind-helm.png` | the Helm chart runs on kind and answers the federated query |
| `phase1-local/logs/federated-query.txt` | the headline query and its response |
| `phase1-local/logs/query-plan.txt` | the gateway query plan as text |
| `phase1-local/logs/es-query.txt` | the ranked Elasticsearch query, the synonym expansion and the top hits |
| `phase1-local/logs/grpc-call.txt` | `Inventory.Availability` called with grpcurl |
| `phase1-local/logs/rest-view.txt` | REST and GraphQL results compared |
| `phase1-local/logs/openapi-lint.txt` | Spectral lint of `openapi/openapi.yaml` |
| `phase1-local/logs/buf-lint.txt`, `supergraph-composition.txt`, `helm-lint.txt` | contract and chart checks |
| `phase1-local/logs/tests-go.txt`, `test-all.txt` | Go unit and Testcontainers results, summary of every layer |
| `phase1-local/logs/seed.txt` | 500 products in Elasticsearch, stock and price rows in PostgreSQL |
| `phase1-local/logs/kind-helm.txt` | pods and the federated query on kind |
| `phase1-local/tests/` | raw test logs and JUnit XML |

## Phase 2: cloud (Azure, AKS)

| File | What it proves |
|---|---|
| `phase2-cloud/screenshots/01-cloud-graphql.png` | the federated query, plan, search and REST view on AKS |
| `phase2-cloud/screenshots/02-cloud-pods.png` | nodes, pods and services on AKS |
| `phase2-cloud/logs/cloud-query.txt` | the same queries against the public endpoints |
| `phase2-cloud/logs/cloud-pods.txt`, `aks.txt` | cluster state |
| `phase2-cloud/resources.txt` | deployed resources from Terraform outputs |
| `phase2-cloud/tests/cloud-test.txt` | cloud smoke test, five checks |

## Phase 3: destroy

| File | What it proves |
|---|---|
| `phase3-destroy/verify-destroyed.txt` | resource group gone, no AKS, PostgreSQL, registry or public IP left |
