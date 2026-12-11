#!/usr/bin/env bash
# Stop the local stack and remove its containers, volumes and project images.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$ROOT"
docker compose down -v --remove-orphans --rmi local
