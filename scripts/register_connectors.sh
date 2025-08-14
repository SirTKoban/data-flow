#!/usr/bin/env bash
set -euo pipefail

echo "Registering Debezium MySQL connector..."
curl -s -X PUT -H "Content-Type: application/json" \
  --data "@connectors/debezium-mysql.json" \
  http://localhost:8083/connectors/cdc-mysql-transactions/config | jq .

echo "Registering S3 sink connector..."
curl -s -X PUT -H "Content-Type: application/json" \
  --data "@connectors/s3-sink.json" \
  http://localhost:8083/connectors/s3-sink-transactions/config | jq .
