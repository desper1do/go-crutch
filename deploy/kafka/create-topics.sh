#!/bin/sh
set -eu

/opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:29092 --create --if-not-exists --topic orders.order-placed.v1 --partitions 3 --replication-factor 1
/opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:29092 --create --if-not-exists --topic infra.probe.v1 --partitions 1 --replication-factor 1 --config retention.ms=3600000
