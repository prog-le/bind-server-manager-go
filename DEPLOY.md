# BIND Manager 跨平台打包与部署方案

## 一、架构概览

```
┌──────────────────────────────────────────────────┐
│              部署节点 (Linux / macOS)              │
│                                                   │
│  ┌──────────────┐      ┌──────────────────────┐  │
│  │  bind-manager │─────→│ PostgreSQL / Redis   │  │
│  │  (Go 二进制)  │      │ (Docker 或外部服务)   │  │
│  └──────┬───────┘      └──────────────────────┘  │
│         │ SSH (2222/2223)                         │
│  ┌──────┴───────┐      ┌──────────────────────┐  │
│  │  BIND Master │ ←─── │  BIND Slave           │  │
│  │  (Docker)    │      │  (Docker)             │  │
│  └──────────────┘      └──────────────────────┘  │
└──────────────────────────────────────────────────┘
```

**组件说明：**

| 组件 | 部署方式 | 跨平台 |
|------|---------|--------|
| Go API 后端 | 编译为本机二进制 | ✅ amd64 / arm64 |
| React 前端 | 嵌入 Go 二进制（`//go:embed`） | ✅ 随二进制分发 |
| PostgreSQL | Docker 或外部托管 | ✅ 平台无关 |
| Redis | Docker 或外部托管 | ✅ 平台无关 |
| BIND Master | Docker（必须 Linux） | ⚠️ 仅 Linux Docker |
| BIND Slave | Docker（必须 Linux） | ⚠️ 仅 Linux Docker |

---

## 二、构建系统

### 2.1 目录结构（目标）

```
bind-server-manager/
├── backend/
│   ├── cmd/server/       # 入口
│   ├── internal/         # 业务代码
│   └── web/              # 嵌入的前端构建产物
├── frontend/
│   └── src/              # React 源码
├── deploy/
│   ├── linux/            # Linux systemd 服务文件
│   ├── darwin/           # macOS launchd plist
│   └── scripts/          # 安装/卸载脚本
├── Makefile              # 主构建入口
└── build/                # 构建产物目录
```

### 2.2 前端嵌入

修改 `backend/cmd/server/main.go`，用 `//go:embed` 嵌入前端构建产物，在 Gin 中通过 `StaticFS` 提供：

```go
//go:embed web/*
var webFS embed.FS

// 在非开发模式下使用嵌入的前端
if !devMode {
    r.Use(static.Serve("/", static.EmbedFolder(webFS, "web")))
}
```

### 2.3 跨平台编译目标

| 平台 | GOOS | GOARCH | 备注 |
|------|------|--------|------|
| Linux amd64 | linux | amd64 | 主要部署目标 |
| Linux arm64 | linux | arm64 | ARM 服务器 (如 AWS Graviton) |
| macOS amd64 | darwin | amd64 | Intel Mac |
| macOS arm64 | darwin | arm64 | Apple Silicon Mac |

### 2.4 构建命令

```bash
# 单平台构建
make build-linux-amd64     # 输出 build/bind-manager-linux-amd64/
make build-linux-arm64
make build-darwin-amd64
make build-darwin-arm64

# 全平台构建
make build-all             # 构建所有平台

# Docker 镜像构建
make docker-image          # 输出 docker.io/bind-manager:latest
```

### 2.5 构建产物结构

每个平台构建产物是一个自包含的目录：

```
bind-manager-linux-amd64/
├── bin/
│   └── bind-manager          # Go 二进制（含前端）
├── deploy/
│   ├── bind-manager.service  # systemd 服务文件
│   ├── install.sh            # 安装脚本
│   └── uninstall.sh          # 卸载脚本
├── docker/
│   ├── docker-compose.yml    # BIND + 数据库编排
│   └── bind-master/          # BIND Master 配置
├── bind-manager.env          # 环境变量模板
└── README.md                 # 部署说明
```

---

## 三、部署方式

### 3.1 Docker Compose 全量部署（推荐）

适合 Linux 服务器，一条命令拉起全部组件：

```yaml
# docker-compose.prod.yml
services:
  bind-manager:
    image: bind-manager:latest
    ports:
      - "8080:8080"
    environment:
      DATABASE_DSN: "host=postgres ..."
      JWT_SECRET: "${JWT_SECRET}"
    depends_on: [postgres, redis]
    # ... BIND 容器同现有 docker-compose.yml

  bind-master:  # 同现有配置
  bind-slave:   # 同现有配置
  postgres:
  redis:
```

### 3.2 二进制 + Docker BIND 混合部署

适用于已有 PostgreSQL/Redis 的场景：

```bash
# 1. 解压构建产物
tar xzf bind-manager-linux-amd64.tar.gz
cd bind-manager-linux-amd64

# 2. 编辑配置
cp bind-manager.env .env
vi .env  # 修改数据库连接等

# 3. 启动 Docker BIND 容器
make docker-up    # 仅启动 BIND Master/Slave

# 4. 启动后端
./deploy/install.sh  # 安装为 systemd 服务
systemctl start bind-manager
```

### 3.3 纯二进制部署（无 Docker）

适用于没有 Docker 的环境，BIND 需要手动安装配置：

```
┌──────────────────────────────────────┐
│  单机部署 (无 Docker)                 │
│                                      │
│  bind-manager (binary)               │
│  PostgreSQL (系统包或外部)            │
│  BIND (系统包 named)                 │
│  Redis (系统包 redis-server)          │
└──────────────────────────────────────┘
```

```bash
# 依赖安装
apt install bind9 postgresql redis-server

# BIND 配置由本系统通过 SSH 本地管理
# 修改 .env: BIND_MASTER_HOST=127.0.0.1
```

---

## 四、CI/CD（GitHub Actions）

```yaml
# .github/workflows/release.yml
jobs:
  build:
    strategy:
      matrix:
        os: [linux, darwin]
        arch: [amd64, arm64]
    steps:
      - uses: actions/setup-go@v5
      - uses: actions/setup-node@v4
      - run: npm ci && npm run build      # 构建前端
      - run: make build-${{ matrix.os }}-${{ matrix.arch }}
      - uses: actions/upload-artifact@v4  # 上传产物

  docker:
    needs: [build]
    steps:
      - run: make docker-build
      - run: docker push bind-manager:latest

  release:
    needs: [build, docker]
    steps:
      - run: gh release create           # 创建 GitHub Release
```

---

## 五、实现计划

| 阶段 | 任务 | 涉及文件 | 工时 |
|------|------|---------|------|
| 1 | 前端嵌入：build 输出到 backend/web，Go embed 提供静态服务 | `main.go` + Makefile | 小 |
| 2 | 构建脚本：跨平台编译 + 打包 tarball | `Makefile` + `build/` | 小 |
| 3 | 部署配置：systemd service、install.sh | `deploy/linux/` | 小 |
| 4 | Docker 镜像：多阶段构建 | `Dockerfile` | 中 |
| 5 | CI/CD：GitHub Actions release workflow | `.github/workflows/` | 中 |
| 6 | 文档：README 补充部署说明 | `README.md` | 小 |

---

是否按此方案实施？先实现 **阶段 1+2**（前端嵌入 + 跨平台脚本），后续可根据需要推进 Docker 镜像和 CI/CD。
