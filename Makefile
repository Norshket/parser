mg_name?="no_name"
mg_version ?= 0

migrate-create:
	docker compose run --rm \
		--user "$(shell id -u):$(shell id -g)" \
		-e GOOSE_COMMAND="create $(mg_name) sql" \
		migrate
	
migrate-up:
	docker compose run --rm -e GOOSE_COMMAND="up" migrate

migrate-down:
	docker compose run --rm \
		-e GOOSE_COMMAND="down-to" \
		-e GOOSE_COMMAND_ARG="$(mg_version)" \
		migrate

migrate-status:
	docker compose run --rm -e GOOSE_COMMAND="status" migrate

app-up:
	docker compose up -d

app-down:
	docker compose down

