# BIND Server Manager

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-blue)](https://golang.org)
[![React](https://img.shields.io/badge/React-18-61dafb)](https://react.dev)
[![License](https://img.shields.io/badge/license-Apache%202.0-green)](LICENSE)

基于 **Go + React** 的 Web 端 BIND DNS 管理平台。通过现代 Web 界面管理 Zone、DNS 记录和权威名称服务器，无需手动编辑区文件或 SSH 登录服务器。

![仪表盘](assets/images/dashboard.png)

## 功能特性

### Zone 与记录管理
- 完整的 SOA 配置，支持 Master 和 Slave 类型
- DNS 记录 CRUD：**A、AAAA、CNAME、MX、TXT、NS、SRV、PTR、CAA** — 每种类型独立格式校验
- **转发 Zone（Forward Zone）**：配置转发目标和策略（only/first）
- 自动生成 NS 记录，同 zone NS 目标自动补 Glue A 记录

![Zone 管理](assets/images/zone-management.png)

### BIND 深度集成
- 自动生成标准 BIND 区文件
- 通过 SSH 远程执行 `named-checkzone` 语法校验
- 通过 `rndc reconfig` 自动注册 Zone——无需手动编辑 `named.conf`
- 记录变更时自动同步区文件并 reload

![DNS 服务器状态](assets/images/dns-server-status.png)

### 合规校验
- RFC 1035 域名标签长度检查（标签 ≤ 63 字符，总长 ≤ 253）
- RFC 2181 CNAME 与其他记录共存冲突检测
- 完全重复记录检测
- Zone 全量一致性扫描（NS 完整性、SOA 字段检查）

### 三权分立 RBAC
- **超级管理员（super_admin）**：所有权限，含用户管理
- **运维管理员（ops_admin）**：Zone、记录、服务器运维操作
- **审计管理员（audit_admin）**：只读权限，可查看审计日志
- 角色感知的前端 UI——`audit_admin` 看不到任何操作按钮

![用户管理](assets/images/user-management.png)

### 运维能力
- 实时 BIND Master/Slave 健康监控（每 15 秒自动轮询）
- 服务器状态仪表盘
- 系统设置页面（服务器 SSH 配置、密码修改、系统参数）
- 完整操作审计日志

![系统设置](assets/images/system-settings.png)

## 快速开始

### 前置要求

- [Go](https://go.dev) 1.22+
- [Node.js](https://nodejs.org) 18+
- [Docker](https://www.docker.com) & [Docker Compose](https://docs.docker.com/compose/)

### 启动

```bash
# 1. 克隆
git clone https://github.com/prog-le/bind-server-manager-go.git
cd bind-server-manager-go

# 2. 安装依赖
make init

# 3. 启动 Docker 环境（BIND Master/Slave + PostgreSQL + Redis）
make docker-up

# 4. 启动开发服务器（两个终端）
# 终端 1 — Go API 服务器（端口 8080）
make backend-dev

# 终端 2 — React 开发服务器（端口 5173，自动代理 /api → 8080）
make frontend-dev
```

打开 [http://localhost:5173](http://localhost:5173) 登录。

### 默认账号

| 用户名 | 密码 | 角色 | 权限说明 |
|--------|------|------|----------|
| `super_admin` | `super123` | 超级管理员 | 完全权限，含用户管理和系统设置 |
| `ops_admin` | `ops123` | 运维管理员 | Zone、记录、服务器运维操作 |
| `audit_admin` | `audit123` | 审计管理员 | 只读，可查看审计日志 |

## 架构

```
┌─────────────────────────────────────────────────────┐
│                   bind-manager                      │
│               (单个 Go 二进制)                       │
│                                                     │
│  ┌─────────────────┐   ┌─────────────────────────┐  │
│  │  REST API (Gin)  │   │  内嵌前端                │  │
│  │  + JWT 认证      │   │  (React, go:embed 嵌入,  │  │
│  │  + 角色权限       │   │   SPA 路由回退)          │  │
│  └────────┬────────┘   └─────────────────────────┘  │
│           │                                          │
│           ▼ SSH (2222 / 2223)                        │
│  ┌────────────────┐        ┌────────────────────┐    │
│  │  BIND Master    │◄──────│  BIND Slave         │    │
│  │  (Docker)       │       │  (Docker)           │    │
│  └────────────────┘        └────────────────────┘    │
│                                                       │
│  ┌────────────────┐        ┌────────────────────┐    │
│  │  PostgreSQL 16  │        │  Redis 7            │    │
│  └────────────────┘        └────────────────────┘    │
└─────────────────────────────────────────────────────┘
```

### 项目结构

```
bind-server-manager/
├── backend/                     # Go 后端
│   ├── cmd/server/main.go       # 入口（go:embed 嵌入前端）
│   └── internal/
│       ├── api/                 # HTTP 层（路由、处理器、中间件）
│       │   ├── middleware/       # JWT 认证 + RBAC 中间件
│       │   └── handler/         # 请求处理器
│       ├── model/               # 数据模型
│       ├── repository/          # 数据库访问层
│       ├── service/             # 业务逻辑层
│       │   └── bind/            # BIND 集成（SSH、rndc、区文件生成）
│       └── config/              # 配置管理
├── frontend/                    # React 前端（Vite + TypeScript + Ant Design）
│   └── src/
│       ├── api/                 # API 客户端
│       ├── components/          # 公共组件（AppLayout）
│       ├── pages/               # 页面组件
│       └── utils/               # 权限工具函数
├── docker/                      # Docker Compose + BIND 容器配置
├── deploy/                      # 部署脚本与 systemd 服务文件
├── Makefile                     # 构建与开发命令
├── DEPLOY.md                    # 部署指南
├── README.md                    # English README
└── README-zh.md                 # 中文 README
```

## 配置

创建 `backend/.env`（参考 `backend/.env.example`）：

```env
# 服务器
SERVER_PORT=8080

# 数据库
DATABASE_DSN="host=127.0.0.1 port=5432 user=bindadmin password=bindadmin_pass dbname=bindmanager sslmode=disable TimeZone=Asia/Shanghai"

# JWT
JWT_SECRET=change-this-in-production

# BIND Master SSH
BIND_MASTER_HOST=127.0.0.1
BIND_MASTER_SSH_PORT=2222
BIND_MASTER_USER=root
BIND_MASTER_PASSWORD=bindadmin

# BIND Slave SSH
BIND_SLAVE_HOST=127.0.0.1
BIND_SLAVE_SSH_PORT=2223
BIND_SLAVE_USER=root
BIND_SLAVE_PASSWORD=bindadmin

# BIND 路径
BIND_ZONE_DIR=/etc/bind/zones
BIND_NAMED_CONF_LOCAL=/etc/bind/named.conf.local
```

## 生产构建

构建单个自包含二进制文件（前端嵌入其中）：

```bash
make backend-build
./bin/bind-manager
```

启动后 `:8080` 同时提供 REST API 和 Web UI。

### 跨平台打包

```bash
# Linux amd64
make build-linux-amd64

# macOS Apple Silicon
make build-darwin-arm64

# 全平台
make build-all
```

每个包（`build/bind-manager-*.tar.gz`）包含：
- `bin/bind-manager` — 单文件二进制（含内嵌前端）
- `bind-manager.env` — 配置模板
- `deploy/` — systemd 服务单元 + 安装/卸载脚本
- `docker/` — BIND 容器编排文件

## API 速查

| 方法 | 端点 | 所需角色 | 说明 |
|------|------|----------|------|
| `GET` | `/api/stats` | 公开 | 仪表盘统计数据 |
| `POST` | `/api/auth/login` | 公开 | 用户登录 |
| `PUT` | `/api/auth/password` | 任何已认证 | 修改本人密码 |
| `GET` | `/api/zones` | 任何已认证 | Zone 列表 |
| `POST` | `/api/zones` | `ops_admin`+ | 创建 Zone |
| `DELETE` | `/api/zones/:id` | `ops_admin`+ | 删除 Zone |
| `POST` | `/api/zones/:id/reload` | `ops_admin`+ | 重新加载 Zone |
| `GET` | `/api/zones/:id/validate` | 任何已认证 | 验证 Zone 配置 |
| `GET` | `/api/zones/:id/records` | 任何已认证 | 记录列表 |
| `POST` | `/api/zones/:id/records` | `ops_admin`+ | 创建记录 |
| `PUT` | `/api/records/:id` | `ops_admin`+ | 更新记录 |
| `DELETE` | `/api/records/:id` | `ops_admin`+ | 删除记录 |
| `GET` | `/api/audit-logs` | `super_admin` / `audit_admin` | 审计日志 |
| `GET/POST/PUT/DELETE` | `/api/users` | `super_admin` | 用户管理 |
| `GET/PUT` | `/api/settings` | `super_admin` | 系统设置 |

## Makefile 命令

| 命令 | 说明 |
|------|------|
| `make init` | 安装 Go 模块 + npm 包 |
| `make docker-up` | 启动 BIND + PostgreSQL + Redis |
| `make docker-down` | 停止所有容器 |
| `make backend-dev` | 启动 Go API 开发服务器 |
| `make frontend-dev` | 启动 Vite 前端开发服务器 |
| `make backend-build` | 生产构建（前端 → `go:embed` → Go 二进制） |
| `make build-linux-amd64` | 交叉编译 + 打包 Linux amd64 |
| `make build-all` | 全平台构建 |
| `make clean` | 清理构建产物 |

## 技术栈

| 层 | 技术 |
|----|------|
| **后端** | Go 1.22, [Gin](https://github.com/gin-gonic/gin), [GORM](https://gorm.io), JWT, bcrypt |
| **前端** | React 18, TypeScript, [Ant Design](https://ant.design), Vite |
| **数据库** | PostgreSQL 16 |
| **缓存** | Redis 7 |
| **DNS 服务器** | BIND 9 — 通过 SSH 管理（rndc、named-checkzone） |
| **基础设施** | Docker Compose |

## 许可证

Apache 2.0
