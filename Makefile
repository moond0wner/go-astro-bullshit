include .env
export

export PROJECT_ROOT=$(shell pwd)

run:
	@go run cmd/main.go

env-up: 
	@docker compose up -d redis

env-down: 
	@docker compose down redis

env-port-forward: 
	@docker compose up -d port-forwarder

env-port-close:
	@docker compose down port-forwarder


app-deploy:
	@docker compose up -d --build app

app-undeploy:
	@docker compose down app


web-deploy: 
	@docker compose up -d --build web-server

web-undeploy: 
	@docker compose down web-server

metrics-up:
	@docker compose up -d prometheus grafana

metrics-down:
	@docker compose stop prometheus grafana
