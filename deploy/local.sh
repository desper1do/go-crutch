#!/bin/bash
set -euo pipefail

for file in .env .env.example; do
  [[ -f "$file" ]] || continue
  while IFS='=' read -r key value || [[ -n "$key" ]]; do
    [[ "$key" =~ ^[A-Z][A-Z0-9_]*$ ]] || continue
    if [[ ! -v "$key" ]]; then
      printf -v "$key" "%s" "${value%$'\r'}"
    fi
  done < "$file"
done

if [[ $1 == test ]]; then
  export KAFKA_EXTERNAL_PORT CATALOG_HTTP_PORT CART_HTTP_PORT ORDERS_HTTP_PORT LOYALTY_HTTP_PORT
  export CATALOG_GRPC_PORT CART_GRPC_PORT LOYALTY_GRPC_PORT
  exec go "$@"
fi

name=$1
prefix=${name^^}
http=${prefix}_HTTP_PORT
grpc=${prefix}_GRPC_PORT
password=${prefix}_DB_PASSWORD

export "${prefix}_SERVICE_NAME=$name" "${prefix}_DATABASE_SCHEMA=$name"
export "${prefix}_HTTP_ADDR=127.0.0.1:${!http}"
if [[ -n "${!grpc:-}" ]]; then
  export "${prefix}_GRPC_ADDR=127.0.0.1:${!grpc}"
fi
export PGPASSWORD="${!password}"
export "${prefix}_DATABASE_URL=postgres://${name}_app@$POSTGRES_HOST:$POSTGRES_PORT/$POSTGRES_DB?sslmode=disable"
export "${prefix}_KAFKA_BROKERS=127.0.0.1:$KAFKA_EXTERNAL_PORT"
exec ".bin/$name"
