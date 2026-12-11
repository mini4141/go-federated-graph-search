# PROGRESS

Started: 2026-12-11. Cloud window start: not started.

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
- [ ] Go microservices
- [ ] GraphQL federation, supergraph
- [ ] gRPC services
- [ ] OpenAPI documented REST
- [ ] Elasticsearch search
- [ ] PostgreSQL
- [ ] Kubernetes and Helm
- [ ] CI/CD
- [ ] Terraform on the cloud (GKE mapped to AKS)

## Phase 1: Local
- [ ] `tests/`: Go and integration reports
- [ ] `logs/`: query plan, ES query, gRPC call, lint output
- [ ] `screenshots/01-graphql.png`, `02-ci.png`

## Phase 2: Cloud (Azure)
- [ ] `screenshots/01-cloud-graphql.png`
- [ ] `logs/cloud-query.txt`, `resources.txt`

## Phase 3: Destroy
- [ ] `scripts/destroy.sh` ran
- [ ] `scripts/verify-destroyed.sh` exit 0, output in `proof/phase3-destroy/verify-destroyed.txt`

## Phase 4: Write-up
- [ ] `docs/PORTFOLIO.md`, `README.md`, `proof/README.md`
- [ ] disk back to baseline (see top)
