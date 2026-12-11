# AI usage

An AI coding assistant (Claude Code) wrote most of the code, scripts, Helm chart and Terraform in this repository from the requirements in `SPECS.md`.

How the output was checked:

- every feature has a test (unit, Testcontainers against real Elasticsearch and PostgreSQL, supergraph composition, `buf lint`, Spectral on the OpenAPI file, `helm lint`) that runs with `scripts/test-all.sh` and in CI;
- the proof folder holds logs and screenshots captured by `scripts/capture-proof.sh` from the running system, not written by hand;
- Terraform runs from this PC only, resources are tagged and removed by `scripts/destroy.sh`, and `scripts/verify-destroyed.sh` checks that nothing billable is left;
- decisions that were not obvious are listed in `docs/DECISIONS.md`.
