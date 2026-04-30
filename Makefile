.PHONY: all docker-up docker-down docker-build backend-dev backend-build frontend-dev frontend-build dev init clean build-all build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-package

# ── 默认 ──
all: docker-build backend-build frontend-build

# ═══════════════════════════════════════════
# Docker 环境
# ═══════════════════════════════════════════

docker-up:
	cd docker && docker compose up -d
	@echo "✅ BIND Master:  localhost:2222 (SSH) / :53 (DNS)"
	@echo "✅ BIND Slave:   localhost:2223 (SSH) / :5354 (DNS)"
	@echo "✅ PostgreSQL:   localhost:5432"
	@echo "✅ Redis:        localhost:6379"

docker-down:
	cd docker && docker compose down

docker-build:
	cd docker && docker compose build

docker-logs:
	cd docker && docker compose logs -f

docker-reset: docker-down
	cd docker && docker compose down -v
	cd docker && docker compose up -d

# ═══════════════════════════════════════════
# Go 后端
# ═══════════════════════════════════════════

backend-dev:
	cd backend && DEV_MODE=true go run ./cmd/server/main.go

backend-build: frontend-build
	cd backend && go build -o ../bin/bind-manager ./cmd/server/main.go
	@echo "✅ 后端编译完成（含内嵌前端）: bin/bind-manager"

backend-test:
	cd backend && go test ./...

backend-tidy:
	cd backend && go mod tidy

# ═══════════════════════════════════════════
# 跨平台打包
# ═══════════════════════════════════════════

# 发布包目录结构
PKG_DIR = build/bind-manager-$(GOOS)-$(GOARCH)
PKG_TAR = build/bind-manager-$(GOOS)-$(GOARCH).tar.gz

build-linux-amd64:
	$(MAKE) _build GOOS=linux GOARCH=amd64

build-linux-arm64:
	$(MAKE) _build GOOS=linux GOARCH=arm64

build-darwin-amd64:
	$(MAKE) _build GOOS=darwin GOARCH=amd64

build-darwin-arm64:
	$(MAKE) _build GOOS=darwin GOARCH=arm64

_build: frontend-build
	@echo "🔨 编译 $(GOOS)/$(GOARCH)..."
	cd backend && GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o ../build/bind-manager-$(GOOS)-$(GOARCH)/bin/bind-manager ./cmd/server/main.go
	@mkdir -p $(PKG_DIR)/deploy $(PKG_DIR)/docker
	@cp -r docker/bind-master docker/bind-slave docker/docker-compose.yml $(PKG_DIR)/docker/ 2>/dev/null || true
	@cp deploy/scripts/install.sh deploy/scripts/uninstall.sh $(PKG_DIR)/deploy/ 2>/dev/null || true
	@cp deploy/linux/bind-manager.service $(PKG_DIR)/deploy/ 2>/dev/null || true
	@cp backend/.env.example $(PKG_DIR)/bind-manager.env
	@cd build && tar czf bind-manager-$(GOOS)-$(GOARCH).tar.gz bind-manager-$(GOOS)-$(GOARCH)
	@echo "✅ 打包完成: build/bind-manager-$(GOOS)-$(GOARCH).tar.gz"

build-all: build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64
	@echo "🎉 全平台构建完成"
	@ls -lh build/*.tar.gz

# ═══════════════════════════════════════════
# React 前端
# ═══════════════════════════════════════════

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build && rm -rf ../backend/cmd/server/web && cp -r dist ../backend/cmd/server/web

frontend-install:
	cd frontend && npm install

# ═══════════════════════════════════════════
# 开发：同时启动后端和前端
# ═══════════════════════════════════════════

dev: docker-up
	@echo "🚀 启动后端 (端口 8080)..."
	@cd backend && DEV_MODE=true go run ./cmd/server/main.go &
	@sleep 2
	@echo "🚀 启动前端 (端口 5173)..."
	@cd frontend && npm run dev &
	@wait

# ═══════════════════════════════════════════
# 初始化项目
# ═══════════════════════════════════════════

init:
	@echo "🔧 初始化 Go 后端..."
	cd backend && go mod download
	@echo "🔧 初始化 React 前端..."
	cd frontend && npm install
	@echo ""
	@echo "✅ 初始化完成！"
	@echo "   启动 Docker 环境:  make docker-up"
	@echo "   启动后端开发:     make backend-dev"
	@echo "   启动前端开发:     make frontend-dev"

# ═══════════════════════════════════════════
# 清理
# ═══════════════════════════════════════════

clean:
	rm -rf bin/ build/ backend/web/ backend/cmd/server/web/
	cd docker && docker compose down -v 2>/dev/null || true
