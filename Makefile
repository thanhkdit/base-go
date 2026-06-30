.PHONY: start deploy init-mod tidy-mod install-wire generate-wire \
        build-docker start-docker restart-docker stop-docker \
        init-migrate migrate build-go

# === Lệnh chính ===
start: tidy-mod install-wire generate-wire build-docker start-docker
start-dev: tidy-mod install-wire generate-wire start-registry-dev start-app-dev
start-prod: tidy-mod install-wire generate-wire start-registry-prod start-app-prod

deploy-dev: tidy-mod generate-wire run-rebuild-dev migrate
deploy-prod: tidy-mod generate-wire run-rebuild-prod migrate

init-mod:
	@if [ ! -f "go.mod" ]; then \
		echo "Initializing go module..."; \
		go mod init go-base-api; \
	else \
		echo "go.mod already exists. Skipping go mod init."; \
	fi

tidy-mod:
	@echo "Running go mod tidy..."
	go mod tidy

install-wire:
	@echo "Installing Wire if not present..."
	go install github.com/google/wire/cmd/wire@v0.6.0

generate-wire:
	@echo "Generating wire dependencies..."
	wire gen ./... || { echo 'Wire failed'; exit 1; }

build-docker:
	@echo "Building Docker containers..."
	docker-compose build --no-cache

start-docker:
	@echo "Starting Docker containers..."
	docker-compose up -d --build

up:
	@echo "Starting Docker containers..."
	docker-compose up

restart-docker:
	@echo "Restarting Docker containers..."
	docker-compose down
	docker-compose up -d --remove-orphans
	docker image prune -f

build-go:
	@echo "Building Go binary in Docker container..."
	docker-compose exec app go build -o ./api-server -buildvcs=false -ldflags="-s -w" || { echo 'Build failed'; exit 1; }

init-migrate:
	@echo "Initializing migration..."
	docker-compose exec app ./api-server init migration || { echo 'Init migration failed'; exit 1; }

migrate:
	@echo "Running database migrations..."
	docker-compose exec app ./api-server migrate up || { echo 'Migrate failed'; exit 1; }

# For dev
start-registry-dev:
	@echo "Running compose up registry..."
	docker-compose -f docker-compose.registry.yml up -d

start-app-dev:
	@echo "Running compose up app..."
	docker-compose -f docker-compose.yml -f docker-compose.dev.yml up -d

down-dev:
	@echo "Running down app and registry..."
	docker-compose -f docker-compose.yml -f docker-compose.dev.yml down
	docker-compose -f docker-compose.registry.yml up down

# For prod
start-registry-prod:
	@echo "Running compose up registry..."
	docker-compose -f docker-compose.registry.yml up -d

start-app-prod:
	@echo "Running compose up app..."
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

down-prod:
	@echo "Running down app and registry..."
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml down
	docker-compose -f docker-compose.registry.yml up down

# Run script
# Build lại sau khi merge code.
run-rebuild-dev:
	@echo "Deploying..."
	./scripts/deploy/rebuild_dev.sh

run-rebuild-prod:
	@echo "Deploying..."
	./scripts/deploy/rebuild_prod.sh

# Xóa các image cũ (Chỉ đánh dấu là image đã xóa chứ chưa xóa trên disk)
# Mặc định keep = 5 (xem trong scripts/registry/cleanup.sh)
run-cleanup:
	@echo "Cleaning registry ..."
	./scripts/registry/cleanup.sh $(keep)

# Rollback về phiên bản trước đó hoặc phiên bản chỉ định.
run-rollback:
	@echo "Rollback to version (tag): $(tag)"
	./scripts/deploy/rollback.sh $(tag)

# Xóa hết những image đã bị đánh dấu là xóa (dọn dẹp disk).
run-garbage-collect:
	@echo "Remove image delete in disk ..."
	./scripts/registry/garbage_collect.sh

# Xóa 1 hoặc nhiều tags trên registry. VD: make remove-registry tags="20250519094147 20250519094148"
remove-tag-registry:
	@echo "Remove tag (version) in registry: $(tags)"
	./scripts/registry/remove_registry.sh $(tags)

# Xem tag đó đang sử dụng digest nào (digest là đoạn mã hóa đại diện nội dung của image)
show-digest-tag:
	@echo "Show digest of tag: $(tag)"
	./scripts/registry/show_digest.sh $(tag)

# Nếu không có app=xxx thì mặc định dùng myapp
app ?= myapp
# Nếu không có container=xxx thì mặc định dùng base_go-app
container ?= base_go-app

#make show-all-registry [app=xxx]
show-all-tags:
	@echo "Show all tags in registry for app: $(app)"
	curl -s http://localhost:5000/v2/$(app)/tags/list | jq .

# Xem tag hiện tại đang sử dụng trong container
#make show-current-tag [app=xxx] [container=xxx]
show-current-tag:
	@container_id=$$(docker ps --filter "name=$(container)" --format "{{.ID}}") && \
	if [ -n "$$container_id" ]; then \
		image_id=$$(docker inspect --format='{{.Image}}' $$container_id) && \
		image_name=$$(docker inspect --format='{{.Config.Image}}' $$container_id) && \
		container_name=$$(docker ps --filter "id=$$container_id" --format "{{.Names}}") && \
		echo "\n📦 Container: $$container_name ($$container_id)" && \
		echo "📋 Image: $$image_name" && \
		for tag in $$(curl -s http://localhost:5000/v2/$(app)/tags/list | jq -r '.tags[]'); do \
			digest=$$(./scripts/registry/show_digest.sh $$tag | grep -o 'sha256:[a-f0-9]*') && \
			if [ "$$image_id" = "$$digest" ]; then \
				echo "✨ Current tag: $$tag\n"; \
				exit 0; \
			fi; \
		done; \
		echo "❗ No matching tag found in registry\n"; \
	else \
		echo "\n❌ Container '$(container)' not found\n" && \
		echo "💡 Available containers:" && \
		docker ps --format "   • {{.Names}} ({{.Image}})"; \
	fi
