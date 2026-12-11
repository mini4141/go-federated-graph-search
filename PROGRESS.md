# PROGRESS

Started: 2026-12-11. Cloud window start: 2026-12-11T12:37:35Z (deploy.sh start; Azure southeastasia).

## Baseline (before build, 2026-12-11)
- Free space on C: 34 GB (238G total, 204G used)
- `docker system df`: Images 3 (2.842 GB), Containers 3, Local volumes 10 (449 MB), Build cache 0
- Containers: roblox-trend-analytics-postgres-1, casebook-embeddings, casebook-vector-db
- Networks: bridge, casebook_default, host, kind, none, roblox-trend-analytics_default
- Volumes: 10 pre-existing (casebook_*, roblox-trend-analytics_*, anonymous)
- kind clusters: none
- Go caches at baseline: see `docs/DECISIONS.md`
- Project compose name / label: `fedgraph`

## Phase 0: scaffold
- [x] README.md, PROGRESS.md, docs/DECISIONS.md, docs/AI_USAGE.md, .gitignore, .gitattributes, .env.example, CI workflow

## Requirement coverage matrix (SPECS section 2)
- [x] Go microservices
- [x] GraphQL federation, supergraph
- [x] gRPC services
- [x] OpenAPI documented REST
- [x] Elasticsearch search
- [x] PostgreSQL
- [x] Kubernetes and Helm
- [x] CI/CD
- [x] Terraform on the cloud (GKE mapped to AKS)

## Phase 1: Local
- [x] `tests/`: Go and integration reports
- [x] `logs/`: query plan, ES query, gRPC call, lint output
- [x] `screenshots/01-graphql.png`, `02-ci.png`

## Phase 2: Cloud (Azure)
- [x] `screenshots/01-cloud-graphql.png`
- [x] `logs/cloud-query.txt`, `resources.txt`

## Phase 3: Destroy
- [x] `scripts/destroy.sh` ran
- [x] `scripts/verify-destroyed.sh` exit 0, output in `proof/phase3-destroy/verify-destroyed.txt`

## Phase 4: Write-up
- [x] `docs/PORTFOLIO.md`, `README.md`, `proof/README.md`
- [x] disk back to baseline (see top): 42 GB free after WSL disk compaction vs 34 GB baseline

## Phase notes
- Phase 1 done 2026-12-11: `scripts/test-all.sh` green locally, CI green on `main` (run 48779990521), proof in `proof/phase1-local/`.
- Phase 2: deploy 12:37Z to 12:59Z (images pushed to ACR, Elasticsearch pod, PostgreSQL Flexible Server), proof captured 12:59Z.
- Phase 3: `destroy.sh` 10 resources destroyed, `verify-destroyed.sh` exit 0, cloud window about 30 min.
