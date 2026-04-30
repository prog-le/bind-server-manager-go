#!/bin/bash
set -e

# ── BIND Server Manager 开发环境初始化脚本 ──

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo "══════════════════════════════════════════════"
echo "  BIND Server Manager — 环境初始化"
echo "══════════════════════════════════════════════"
echo ""

# ── 1. 检查 Docker ──
echo ">>> 1/4 检查 Docker..."
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装。请先安装 Docker Desktop。"
    exit 1
fi
echo "✅ Docker 已安装"

# ── 2. 启动 Docker 环境 ──
echo ""
echo ">>> 2/4 启动 Docker 环境 (BIND Master/Slave + PostgreSQL + Redis)..."
cd "$PROJECT_DIR/docker"
docker compose down -v 2>/dev/null || true
docker compose up -d
echo "✅ Docker 环境已启动"
echo "   BIND Master:  localhost:2222 (SSH) / :53 (DNS)"
echo "   BIND Slave:   localhost:2223 (SSH) / :5353 (DNS)"
echo "   PostgreSQL:   localhost:5432"
echo "   Redis:        localhost:6379"

# ── 3. 等待数据库就绪 ──
echo ""
echo ">>> 3/4 等待 PostgreSQL 就绪..."
for i in $(seq 1 30); do
    if docker exec bind-pg pg_isready -U bindadmin -d bindmanager &>/dev/null; then
        echo "✅ PostgreSQL 就绪"
        break
    fi
    if [ "$i" -eq 30 ]; then
        echo "⚠️  PostgreSQL 未能就绪（超时），请检查 docker logs bind-pg"
    fi
    sleep 1
done

# ── 4. 初始化 Go 后端 ──
echo ""
echo ">>> 4/4 安装 Go 依赖..."
cd "$PROJECT_DIR/backend"
go mod download 2>/dev/null || go mod tidy
echo "✅ Go 依赖安装完成"

# ── 安装前端依赖 ──
echo ""
echo ">>> 安装前端依赖..."
cd "$PROJECT_DIR/frontend"
npm install --silent 2>/dev/null || npm install
echo "✅ 前端依赖安装完成"

echo ""
echo "══════════════════════════════════════════════"
echo "  环境初始化完成！"
echo ""
echo "  启动开发服务器:"
echo "    后端:  cd backend && go run ./cmd/server/main.go"
echo "    前端:  cd frontend && npm run dev"
echo ""
echo "  后端 API:    http://localhost:8080/api/health"
echo "  前端页面:    http://localhost:5173"
echo "══════════════════════════════════════════════"
