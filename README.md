# BIND Server Manager

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-blue)](https://golang.org)
[![React](https://img.shields.io/badge/React-18-61dafb)](https://react.dev)
[![License](https://img.shields.io/badge/license-Apache%202.0-green)](LICENSE)

A web-based BIND DNS management platform with a **Go backend** and **React frontend** — manage zones, DNS records, and authoritative name servers through a modern UI without manual zone file editing.

> Built for operators who need to manage BIND9 at scale through a web interface instead of SSHing into servers and editing zone files by hand.

![Dashboard](assets/images/dashboard.png)

## Features

### Zone & Record Management
- Full SOA configuration for master zones
- DNS record CRUD: **A, AAAA, CNAME, MX, TXT, NS, SRV, PTR, CAA** — each with per-type format validation
- Forward zones with configurable forwarders and policy (only/first)
- Automatic NS record generation with glue A records for in-zone targets

![Zone Management](assets/images/zone-management.png)

### BIND Integration
- Automatic zone file generation with proper BIND syntax
- Remote `named-checkzone` validation via SSH before reload
- Zone registration via `rndc reconfig` — no manual `named.conf` editing
- Automatic zone file sync on every record change

![DNS Server Status](assets/images/dns-server-status.png)

### Validation & Compliance
- RFC 1035 label length checks (63 chars per label, 253 total)
- RFC 2181 CNAME conflict detection
- Duplicate record detection
- Zone-wide consistency scanning (NS completeness, SOA field checks)

### Security & Access Control
- **Three-role RBAC**: Super Admin, Operations Admin, Audit Admin
- JWT authentication with bcrypt password storage
- Permission-gated UI — `audit_admin` sees a read-only interface
- Full audit logging with operation history

![User Management](assets/images/user-management.png)

### Operations
- Real-time BIND master/slave health monitoring (auto-polling every 15s)
- Server status dashboard
- System settings page (server config, password change, system parameters)

![System Settings](assets/images/system-settings.png)

## Quick Start

### Prerequisites

- [Go](https://go.dev) 1.22+
- [Node.js](https://nodejs.org) 18+
- [Docker](https://www.docker.com) & [Docker Compose](https://docs.docker.com/compose/) (for BIND containers)

### Setup

```bash
# 1. Clone
git clone https://github.com/prog-le/bind-server-manager-go.git
cd bind-server-manager-go

# 2. Install dependencies
make init

# 3. Start BIND Master, Slave, PostgreSQL, and Redis
make docker-up

# 4. Start development (two terminals)
# Terminal 1 — Go API server (port 8080)
make backend-dev

# Terminal 2 — React dev server (port 5173, proxies /api → 8080)
make frontend-dev
```

Open [http://localhost:5173](http://localhost:5173) and log in.

### Default Accounts

| Username | Password | Role |
|----------|----------|------|
| `super_admin` | `super123` | Full access — manage everything including users |
| `ops_admin` | `ops123` | Operational tasks — zones, records, servers |
| `audit_admin` | `audit123` | Read-only — view zones, audit logs |

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                   bind-manager                      │
│               (single Go binary)                    │
│                                                     │
│  ┌─────────────────┐   ┌─────────────────────────┐  │
│  │  REST API (Gin)  │   │  Embedded Frontend       │  │
│  │  + JWT auth      │   │  (React, served via      │  │
│  │  + RBAC          │   │   go:embed + SPA router) │  │
│  └────────┬────────┘   └─────────────────────────┘  │
│           │                                          │
│           ▼ SSH (ports 2222 / 2223)                  │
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

### Project Structure

```
bind-server-manager/
├── backend/                     # Go backend
│   ├── cmd/server/main.go       # Entry point (go:embed frontend)
│   └── internal/
│       ├── api/                 # HTTP layer (router, handlers, middleware)
│       │   ├── middleware/       # JWT auth + RBAC middleware
│       │   └── handler/         # Request handlers
│       ├── model/               # Data models (Zone, Record, User, etc.)
│       ├── repository/          # Database access layer
│       ├── service/             # Business logic
│       │   └── bind/            # BIND integration (SSH, rndc, zone file gen)
│       └── config/              # Environment-based configuration
├── frontend/                    # React frontend (Vite + TypeScript + Ant Design)
│   └── src/
│       ├── api/                 # Axios API client modules
│       ├── components/          # Shared components (AppLayout)
│       ├── pages/               # Page components
│       └── utils/               # Permission helpers
├── docker/                      # Docker Compose + BIND container configs
│   ├── docker-compose.yml
│   ├── bind-master/
│   └── bind-slave/
├── deploy/                      # Deployment scripts & service files
│   ├── linux/                   # systemd unit file
│   └── scripts/                 # install.sh / uninstall.sh
├── Makefile                     # Build & dev commands
└── DEPLOY.md                    # Deployment guide
```

## Configuration

Create `backend/.env` (template at `backend/.env.example`):

```env
# Server
SERVER_PORT=8080

# Database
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

# BIND paths
BIND_ZONE_DIR=/etc/bind/zones
BIND_NAMED_CONF_LOCAL=/etc/bind/named.conf.local
```

## Production Build

Build a single self-contained binary with the frontend embedded:

```bash
make backend-build
./bin/bind-manager
```

This starts the server on `:8080` serving both the REST API and web UI — no separate frontend server needed.

### Cross-Platform Packaging

```bash
# Linux amd64 (primary target)
make build-linux-amd64

# macOS Apple Silicon
make build-darwin-arm64

# All platforms
make build-all
```

Each package (`build/bind-manager-*.tar.gz`) contains:
- `bin/bind-manager` — single binary with embedded frontend
- `bind-manager.env` — configuration template
- `deploy/` — systemd service unit + install/uninstall scripts
- `docker/` — BIND container orchestrations

## API Overview

| Method | Endpoint | Required Role | Description |
|--------|----------|---------------|-------------|
| `GET` | `/api/stats` | Public | Dashboard stats |
| `POST` | `/api/auth/login` | Public | Login |
| `PUT` | `/api/auth/password` | Any auth | Change own password |
| `GET` | `/api/zones` | Any auth | List zones |
| `POST` | `/api/zones` | `ops_admin`+ | Create zone |
| `DELETE` | `/api/zones/:id` | `ops_admin`+ | Delete zone |
| `POST` | `/api/zones/:id/reload` | `ops_admin`+ | Reload zone |
| `GET` | `/api/zones/:id/validate` | Any auth | Validate zone |
| `GET` | `/api/zones/:id/records` | Any auth | List records |
| `POST` | `/api/zones/:id/records` | `ops_admin`+ | Create record |
| `PUT` | `/api/records/:id` | `ops_admin`+ | Update record |
| `DELETE` | `/api/records/:id` | `ops_admin`+ | Delete record |
| `GET` | `/api/audit-logs` | `super_admin` / `audit_admin` | Audit logs |
| `GET/POST/PUT/DELETE` | `/api/users` | `super_admin` | User management |
| `GET/PUT` | `/api/settings` | `super_admin` | System settings |

## Makefile Reference

| Command | Description |
|---------|-------------|
| `make init` | Install Go modules + npm packages |
| `make docker-up` | Start BIND + PostgreSQL + Redis |
| `make docker-down` | Stop all containers |
| `make backend-dev` | Start Go API server (`DEV_MODE=true`) |
| `make frontend-dev` | Start Vite dev server (port 5173) |
| `make backend-build` | Production build: frontend → `go:embed` → Go binary |
| `make build-linux-amd64` | Cross-compile + package for Linux amd64 |
| `make build-all` | Build for all target platforms |
| `make clean` | Remove build artifacts |

## Technology Stack

| Layer | Technology |
|-------|-----------|
| **Backend** | Go 1.22, [Gin](https://github.com/gin-gonic/gin), [GORM](https://gorm.io), [JWT](https://github.com/golang-jwt/jwt), [bcrypt](https://golang.org/x/crypto) |
| **Frontend** | React 18, TypeScript, [Ant Design](https://ant.design), Vite |
| **Database** | PostgreSQL 16 |
| **Cache** | Redis 7 |
| **DNS Server** | BIND 9 — managed via SSH (`rndc`, `named-checkzone`) |
| **Infrastructure** | Docker Compose |

## License

Apache 2.0
