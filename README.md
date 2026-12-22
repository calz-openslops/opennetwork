# opennetwork — Self-Hosted Network Monitoring Suite

**opennetwork** (part of the [openslops.com](https://openslops.com) product family) is a self-hosted network monitoring suite built with Go, Vue 3, PostgreSQL, and Redis.

## ✨ Features

* **Tool 1 — Bandwidth Monitor:** Real-time and Zabbix-style precise time-window SNMP interface graphs (`LIVE 5m`, `5m`, `15m`, `30m`, `1h`, `6h`, `24h`, `7d`, `30d`, `Custom`) with configurable refresh intervals (`5s`–`5m` / `Off`) and per-user persistent grid layouts.
  * Full **SNMP v2c & SNMP v3** (`noAuthNoPriv`, `authNoPriv`, `authPriv` with MD5/SHA/SHA224–512 and DES/AES/AES192/AES256) plus live **Test Connection**.
  * Device templates & system health polling (CPU, RAM, Temperature, Used Ports, Uptime) for **MikroTik**, **FortiGate**, **Cisco Switch**, **UniFi AP**, **Ruijie Switch**, and **TP-Link Switch**.
* **Tool 2 — Device Monitor:** Uptime-Kuma style **ICMP Ping** & **Docker Container** monitoring with monitor **Groups**, group alert policies (`Per Device`, `Group Outage Only`, `Muted`), heartbeat bars, 24h/30d uptime stats, latency graphs, and persisted outage/recovery alerts.
* **Tool 3 — Ping Performance:** Historical multi-packet ICMP latency, jitter, and packet-loss tracking (plus HTTP/HTTPS response timing) for DNS resolvers, URLs, and servers with `Compare All`, P95, baseline verdicts, and threshold alerting.
* **Tool 4 — Speed Test:** Pure-Go multi-stream **Local & Global** bandwidth test across 34+ countries with Cloudflare Global Edge fallback, live gauge, server ping check, and persistent history.
* **Tool 5 — Router Logs:** Centralized **Syslog (UDP/TCP `:5514`)** and **UniFi Controller API** log recorder powered by PostgreSQL (`pgxpool.CopyFrom` + GIN full-text search) and Redis Pub/Sub live tail.
  * Supports **MikroTik (RouterOS v6/v7)**, **FortiGate (FortiOS)**, **UniFi OS / Cloud Key / UniFi App**, and **Local Docker UniFi Controller**.
  * Clean search & IP policy audit filtering, master **Enable / Disable** recording switch, retention management, CSV audit export, and modal log inspection.
* **Alerts, RBAC & UI:** Telegram (with automatic plain-text fallback) and Mattermost webhooks, Admin/Guest access control, Dark & Light themes, collapsible sidebar, and unified `AppModal` popup editors.

## 🚀 Quick Start (Docker Compose)

> **v1.0.0 Upgrade Note:** Starting with `v1.0.0`, **opennetwork** uses **PostgreSQL 17** and **Redis 7** instead of SQLite.

Start the full stack (`postgres`, `redis`, and `opennetwork-monitor`):

```bash
docker compose up -d --build
```

Or pull the pre-built multi-arch image (`amd64` / `arm64`) from GitHub Container Registry:

```bash
docker pull ghcr.io/calz-openslops/opennetwork:1.0.1
docker pull ghcr.io/calz-openslops/opennetwork:latest
```

Example `docker-compose.yml` using the GHCR image:

```yaml
services:
  postgres:
    image: postgres:17-alpine
    container_name: opennetwork-postgres
    environment:
      POSTGRES_USER: ${POSTGRES_USER:-opennetwork}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-opennetwork}
      POSTGRES_DB: ${POSTGRES_DB:-opennetwork}
    volumes:
      # Local bind mount keeps PostgreSQL data safe across re-pulls, down -v, and folder moves
      - ./data/postgres:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER:-opennetwork} -d ${POSTGRES_DB:-opennetwork}"]
      interval: 5s
      timeout: 5s
      retries: 10
    restart: unless-stopped

  redis:
    image: redis:7-alpine
    container_name: opennetwork-redis
    command: ["redis-server", "--save", "60", "1", "--loglevel", "warning"]
    volumes:
      - ./data/redis:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 5s
      retries: 10
    restart: unless-stopped

  opennetwork-monitor:
    image: ghcr.io/calz-openslops/opennetwork:latest
    container_name: opennetwork-monitor
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    ports:
      - "8014:8014"
      - "5514:5514/udp"
      - "5514:5514/tcp"
    environment:
      DATABASE_URL: ${DATABASE_URL:-postgres://opennetwork:opennetwork@postgres:5432/opennetwork?sslmode=disable}
      REDIS_ADDR: ${REDIS_ADDR:-redis:6379}
      REDIS_PASSWORD: ${REDIS_PASSWORD:-}
      OPENNETWORK_PORT: "8014"
      SYSLOG_PORT: "5514"
    volumes:
      # Read-only Docker socket access (required for local Docker Container monitoring in Tool 2)
      - /var/run/docker.sock:/var/run/docker.sock:ro
    restart: unless-stopped
```

> **Data Persistence & Upgrades:** Database files are stored directly on your host in `./data/postgres` and `./data/redis`, so they remain safe across `docker compose pull && docker compose up -d`, `docker compose down -v`, and folder backups.
> **Docker Socket Note:** Mounting `/var/run/docker.sock:/var/run/docker.sock:ro` is required to browse and monitor local Docker containers via **Tool 2 (Device Monitor)**.

Once running, access the dashboard at `http://<your-server-ip>:8014`.

### Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://opennetwork:opennetwork@localhost:5432/opennetwork?sslmode=disable` | PostgreSQL connection string |
| `REDIS_ADDR` | `localhost:6379` | Redis `host:port` address |
| `REDIS_PASSWORD` | _(empty)_ | Redis password (optional) |
| `REDIS_DB` | `0` | Redis database index |
| `OPENNETWORK_PORT` | `8014` | Web UI & API HTTP port |
| `SYSLOG_PORT` | `5514` | Syslog UDP/TCP receiver port (Tool 5) |

## 🔐 Default Login

* **User:** `admin`
* **Password:** `opennetwork`

> Note: Change the default password and database credentials immediately in production (**General Settings → User Access** and `.env`).

## 📡 Router Logs Setup Quick Reference (Tool 5)

* **MikroTik (RouterOS v6 / v7):**
  ```routeros
  /system logging action add name=opennetwork target=remote remote=<OPENNETWORK_IP> remote-port=5514
  /system logging add topics=info action=opennetwork
  /system logging add topics=warning action=opennetwork
  /system logging add topics=error action=opennetwork
  /system logging add topics=critical action=opennetwork
  ```
* **FortiGate (FortiOS):**
  ```fortios
  config log syslogd setting
    set status enable
    set server "<OPENNETWORK_IP>"
    set port 5514
    set mode udp
  end
  ```
* **UniFi OS / Cloud Key / UniFi App & Local Docker Controller:**
  * Create a **local-only** admin (or API key on UniFi OS) in UniFi Network, then add it under **Router Logs → Settings → + Add Log Source** (use `https://<host>` for UniFi OS or `https://<host>:8443` for Local Docker Controller).
  * Optional: also point UniFi Network remote syslog / SIEM at `<OPENNETWORK_IP>:5514`.

## 🛠️ Local Development

Backend (Go 1.26+):
```bash
cd backend
export DATABASE_URL="postgres://opennetwork:opennetwork@localhost:5432/opennetwork?sslmode=disable"
export REDIS_ADDR="localhost:6379"
go mod download
go run cmd/opennetwork/main.go
```

Frontend (Vue 3 + Vite):
```bash
cd frontend
npm install
npm run dev
```

## 📦 Built With
* **Go** — Backend API, SNMP v2c/v3 poller, ICMP/Docker/HTTP monitors, speed test engine, Syslog UDP/TCP collector, and UniFi API poller.
* **PostgreSQL 17 & Redis 7** — Time-series/log storage with GIN full-text search, `pgxpool.CopyFrom` bulk ingestion, session caching, and Pub/Sub live streaming.
* **Vue.js 3 + Tailwind CSS + ApexCharts** — Frontend dashboard.
