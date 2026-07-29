run:
	go run ./cmd/api/api.go

build:
	go build -o bin/api ./cmd/api/api.go

test:
	go test ./... -v -cover

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# Sobe a api dentro do Docker com dlv headless em :2345 (usar com a config
# "Attach: Docker" do VS Code). Postgres/redis sobem juntos via depends_on.
docker-debug:
	docker-compose -f docker-compose.yml -f docker-compose.debug.yml up --build

# Roda dlv headless direto na máquina, fora do VS Code, escutando em :2345
# (usar com a config "Attach: Localhost"). Suba as dependências antes com
# `make docker-up` ou aponte POSTGRES_DSN/REDIS_ADDR do .env para outro host.
# Requer: go install github.com/go-delve/delve/cmd/dlv@latest
debug-local:
	dlv debug ./cmd/api --headless --listen=:2345 --api-version=2 --accept-multiclient

tidy:
	go mod tidy
