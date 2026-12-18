#!/bin/bash
set -euo pipefail

export COMPOSE_PROJECT_NAME="go-crutch-check-$(date +%s)-$$"
export IMAGE_PREFIX=go-crutch-check
export COMPOSE_SUBNET="${CHECK_SUBNET:-10.245.131.0/28}"
export POSTGRES_PORT=15432 KAFKA_EXTERNAL_PORT=19092
export CATALOG_HTTP_PORT=18081 CART_HTTP_PORT=18082 ORDERS_HTTP_PORT=18083 LOYALTY_HTTP_PORT=18084
export CATALOG_GRPC_PORT=21051 CART_GRPC_PORT=21052 LOYALTY_GRPC_PORT=21054

trap 'docker compose down --volumes' EXIT
docker compose up --wait --wait-timeout 180 --build
go test -count=1 -tags=e2e -v ./tests/e2e
docker compose stop catalog cart orders loyalty
for name in catalog cart orders loyalty; do
  test "$(docker inspect --format '{{.State.ExitCode}}' "$(docker compose ps -aq "$name")")" = 0
done
