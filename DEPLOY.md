# BIND Manager — 跨平台打包与部署方案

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
| BIND Master | Docker（必须 Linux） | ⚠️ 仅 Linux 容器 |
| BIND Slave | Docker（必须 Linux） | ⚠️ 仅 Linux 容器 |

---

## 二、构建系统

### 2.1 目录结构

```
bind-server-manager/
├── backend/
│   ├── cmd/server/       # 入口，构建时嵌入前端产物
│   ├── internal/         # 业务代码
│   └── web/              # 构建时生成，前端构建产物
├── frontend/
│   └── src/              # React 源码
├── deploy/
│   ├── linux/            # Linux systemd 服务文件
│   ├── darwin/           # macOS launchd plist（待实现）
│   └── scripts/          # 安装/卸载脚本
├── docker/
│   ├── docker-compose.yml # 开发环境编排（BIND + 数据库）
│   ├── bind-master/       # BIND Master Dockerfile + 配置
│   └── bind-slave/        # BIND Slave Dockerfile + 配置
├── Makefile              # 主构建入口
└── build/                # 构建产物目录（git ignored，由 make 生成）
```

### 2.2 跨平台编译目标

| 平台 | GOOS | GOARCH | 备注 |
|------|------|--------|------|
| Linux amd64 | linux | amd64 | 主要部署目标 |
| Linux arm64 | linux | arm64 | ARM 服务器（如 AWS Graviton） |
| macOS amd64 | darwin | amd64 | Intel Mac |
| macOS arm64 | darwin | arm64 | Apple Silicon Mac |

### 2.3 构建命令

```bash
# 全量构建（Docker 镜像 + 后端 + 前端）
make all

# 单平台发布包
make build-linux-amd64     # 输出 build/bind-manager-linux-amd64/
make build-linux-arm64
make build-darwin-amd64
make build-darwin-arm64

# 全平台发布包
make build-all             # 构建所有平台并打包 tarball

# Docker 开发环境
make docker-up             # 启动 BIND Master/Slave + PostgreSQL + Redis
make docker-build          # 重新构建 Docker 镜像

# 本地开发
make dev                   # 启动 Docker 容器 + 后端热重载 + 前端热重载
```

### 2.4 构建产物结构

每个平台的发布包是一个自包含目录，`make build-*` 会自动打包为 `.tar.gz`：

```
bind-manager-linux-amd64/
├── bin/
│   └── bind-manager          # Go 二进制（内嵌前端）
├── deploy/
│   ├── bind-manager.service  # systemd 服务文件
│   ├── install.sh            # 安装脚本
│   └── uninstall.sh          # 卸载脚本
├── docker/
│   ├── docker-compose.yml    # BIND + 数据库编排
│   └── bind-master/          # BIND Master 配置
├── bind-manager.env          # 环境变量模板（源自 backend/.env.example）
└── README.md                 # 部署说明
```

---

## 三、部署方式

### 3.1 Docker Compose 全量部署（推荐开发环境）

项目根目录下的 `docker/docker-compose.yml` 已定义全部基础设施，适合开发或小规模部署：

```bash
# 启动全部服务
make docker-up

# 确认服务运行
docker compose -f docker/docker-compose.yml ps

# 生产环境：复制文件并编辑环境变量
cp docker/docker-compose.yml docker-compose.prod.yml
# 按需修改端口、密码、持久化路径等
vi docker-compose.prod.yml
docker compose -f docker-compose.prod.yml up -d
```

该 compose 文件包含：
- **bind-master** — 权威 DNS 主服务器（SSH 端口 2222）
- **bind-slave** — 权威 DNS 从服务器（SSH 端口 2223）
- **postgres** — PostgreSQL 16（端口 5432）
- **redis** — Redis 7（端口 6379）

### 3.2 二进制 + Docker BIND 混合部署

适用于已有 PostgreSQL / Redis 的场景，仅通过 Docker 运行 BIND，应用以二进制形式直接部署：

```bash
# 1. 解压发布包
tar xzf build/bind-manager-linux-amd64.tar.gz
cd bind-manager-linux-amd64

# 2. 编辑配置
cp bind-manager.env .env
vi .env  # 修改数据库连接、JWT 密钥等

# 3. 启动 Docker BIND 容器
cd docker && docker compose up -d bind-master bind-slave

# 4. 安装并启动后端应用
sudo ./deploy/install.sh      # 安装为 systemd 服务，自动创建用户
systemctl start bind-manager
```

### 3.3 纯二进制部署（无 Docker）

适用于无法运行 Docker 的环境，BIND 需通过系统包管理安装：

```bash
# 依赖安装
apt install bind9 postgresql redis-server

# BIND 配置由本系统通过 SSH 本地管理
# 修改 .env: BIND_MASTER_HOST=127.0.0.1
# BIND Slave 可选，单机部署可省略

# 启动后端
sudo ./deploy/install.sh
systemctl start bind-manager
```

---

## 四、运维管理

### 4.1 systemd 服务

安装脚本会自动注册服务。服务文件见 `deploy/linux/bind-manager.service`：

```bash
systemctl status bind-manager   # 查看状态
journalctl -u bind-manager -f   # 实时日志
systemctl enable bind-manager   # 开机自启
```

服务使用专用系统用户 `bindmgr` 运行，启用 `ProtectSystem=strict` 等安全沙箱策略。

### 4.2 环境变量

配置源自 `backend/.env.example`，关键变量：

| 变量 | 说明 |
|------|------|
| `DATABASE_DSN` | PostgreSQL 连接字符串 |
| `REDIS_ADDR` | Redis 地址 |
| `JWT_SECRET` | JWT 签名密钥（生产环境务必修改） |
| `BIND_MASTER_HOST` | BIND Master SSH 地址 |
| `BIND_MASTER_PASSWORD` | BIND Master SSH 密码或密钥路径 |

---

## 五、CI/CD（GitHub Actions 模板）

以下 workflow 供参考，需在仓库中创建 `.github/workflows/release.yml` 后启用：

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
      - uses: actions/upload-artifact@v4

  release:
    needs: [build]
    steps:
      - run: gh release create            # 创建 GitHub Release
        # 需配置 GITHUB_TOKEN 权限
```

---

## 六、Makefile 快速参考

| 命令 | 说明 |
|------|------|
| `make all` | Docker 镜像 + 后端 + 前端全量构建 |
| `make dev` | 启动 Docker + 后端热重载 + 前端热重载 |
| `make frontend-build` | 构建前端并复制到 `backend/cmd/server/web/` |
| `make backend-build` | 编译 Go 二进制（含内嵌前端）到 `bin/bind-manager` |
| `make backend-test` | 运行后端测试 |
| `make build-all` | 全平台交叉编译 + 打包 tarball |
| `make init` | 初始化项目（下载 Go 依赖 + npm install） |
| `make clean` | 清理构建产物和 Docker 卷 |
