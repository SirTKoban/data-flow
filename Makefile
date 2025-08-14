ifneq (,$(wildcard .env))
include .env
export
endif

CONNECT_URL ?= http://localhost:8083

.PHONY: up down ps logs minio bucket connectors connectors-clean prune test-env

up:
	docker compose up -d --build

down:
	docker compose down -v --remove-orphans

ps:
	docker compose ps

logs:
	docker compose logs -f mysql kafka connect s3

minio:
	@echo "MinIO console:  http://localhost:9001"
	@echo "User:           $(MINIO_ROOT_USER)"
	@echo "Password:       $(MINIO_ROOT_PASSWORD)"

bucket:
	@if [ -z "$(MINIO_BUCKET)" ]; then echo "ERROR: MINIO_BUCKET is empty"; exit 1; fi
	docker compose run --rm mc mb --ignore-existing local/$(MINIO_BUCKET)
	docker compose run --rm mc ls local

connectors:
	@echo "Register Debezium source..."
	curl -s -X POST -H "Content-Type: application/json" \
	  --data @connectors/debezium-mysql.json \
	  $(CONNECT_URL)/connectors | jq .
	@echo "Register S3 sink..."
	curl -s -X POST -H "Content-Type: application/json" \
	  --data @connectors/s3-sink.json \
	  $(CONNECT_URL)/connectors | jq .

connectors-clean:
	- curl -s -X DELETE $(CONNECT_URL)/connectors/s3-sink-transactions | jq .
	- curl -s -X DELETE $(CONNECT_URL)/connectors/cdc-mysql-transactions | jq .

prune:
	docker compose run --rm pruner

test-env:
	@echo "MYSQL_DATABASE=$(MYSQL_DATABASE)"
	@echo "MINIO_BUCKET=$(MINIO_BUCKET)"
	@echo "CONNECT_URL=$(CONNECT_URL)"
