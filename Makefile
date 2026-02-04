.PHONY: all build aifoxos foxworker admin clean test run-aifoxos run-foxworker run-admin
.PHONY: docker-up docker-down docker-build docker-logs docker-ps docker-clean
.PHONY: init-db tidy fmt lint

all: build

build: aifoxos foxworker admin

aifoxos:
	@echo "Building aifoxos..."
	cd cmd/aifoxos && go build -o ../../bin/aifoxos.exe

foxworker:
	@echo "Building foxworker..."
	cd cmd/foxworker && go build -o ../../bin/foxworker.exe

admin:
	@echo "Building foxworker admin..."
	cd cmd/foxworker-admin && go build -o ../../bin/foxworker-admin.exe

clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f aifoxos foxworker foxworker-admin

test:
	@echo "Running tests..."
	go test -v ./...

run-aifoxos: aifoxos
	@echo "Running aifoxos..."
	./bin/aifoxos.exe -config configs/aifoxos.yaml

run-foxworker: foxworker
	@echo "Running foxworker..."
	./bin/foxworker.exe -config configs/foxworker.yaml

run-admin: admin
	@echo "Running foxworker admin..."
	./bin/foxworker-admin.exe -config configs/foxworker-admin.yaml

init-db:
	@echo "Initializing database..."
	psql -U postgres -d aifoxos -f configs/schema.sql

tidy:
	@echo "Tidying go.mod..."
	go mod tidy

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Linting..."
	golangci-lint run

# Docker 命令
docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

docker-down-v:
	@echo "Stopping Docker containers and removing volumes..."
	docker-compose down -v

docker-build:
	@echo "Building Docker images..."
	docker-compose build

docker-logs:
	@echo "Showing Docker logs..."
	docker-compose logs -f

docker-ps:
	@echo "Showing Docker containers..."
	docker-compose ps

docker-clean:
	@echo "Cleaning Docker resources..."
	docker-compose down -v
	docker system prune -f

docker-restart:
	@echo "Restarting Docker containers..."
	docker-compose restart

# Docker 初始化
docker-init:
	@echo "Initializing Ollama model..."
	bash docker-init.sh

# 特定服务命令
docker-restart-aifoxos:
	docker-compose restart aifoxos

docker-restart-foxworker:
	docker-compose restart foxworker

docker-logs-aifoxos:
	docker-compose logs -f aifoxos

docker-logs-foxworker:
	docker-compose logs -f foxworker

# 生产环境 Docker
docker-up-prod:
	@echo "Starting Docker containers in production mode..."
	docker-compose -f docker-compose.yml up -d

# 开发环境 Docker
docker-up-dev:
	@echo "Starting Docker containers in development mode..."
	docker-compose -f docker-compose.dev.yml up -d
