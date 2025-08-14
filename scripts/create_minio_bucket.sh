#!/usr/bin/env bash
set -euo pipefail

MC="docker run --rm --network cdc-s3-flow_cdcnet -e MC_HOST_local=http://${MINIO_ROOT_USER}:${MINIO_ROOT_PASSWORD}@s3:9000 minio/mc:latest"

# Create alias and bucket if missing
$MC mb --ignore-existing local/${MINIO_BUCKET}
$MC ls local
