# opennetwork — Network Bandwidth & Device Monitor

**opennetwork** (part of the [openslops.com](https://openslops.com) product family) is a lightweight, self-hosted network monitoring suite built with Go, Vue.js, and SQLite.

## ✨ Features

* **Tool 1 — Bandwidth Monitor:** Real-time and Zabbix-style precise time-window SNMP interface graphs (`LIVE 5m`, `5m`, `15m`, `30m`, `1h`, `6h`, `24h`, `7d`, `30d`, `Custom`) with configurable refresh intervals (`5s`–`5m` / `Off`) and per-user persistent grid layouts.
* **SNMP v2c & Full SNMP v3 Support:** Dedicated SNMP version selector with `noAuthNoPriv`, `authNoPriv`, and `authPriv` (`MD5`, `SHA`, `SHA224`–`SHA512`, `DES`, `AES`, `AES192`, `AES256`) plus live **Test Connection** verification.
* **Device Templates & Health Monitoring:** Auto-detect or select templates for **MikroTik**, **FortiGate**, **Cisco Switch**, **UniFi AP**, **Ruijie Switch**, and **TP-Link Switch** to track CPU, RAM, Temperature, Used Ports, and Uptime.
* **Tool 2 — Device Monitor:** Uptime-Kuma style **ICMP Ping** & **Docker Container** monitoring with monitor **Groups**, group alert policies (`Per Device`, `Group Outage Only`, `Muted`), heartbeat bars, 24h/30d uptime stats, latency graphs, and status-change event logs.
* **Telegram & Mattermost Alerts:** Threshold-based bandwidth alerts and instant online/offline ping alerts.
* **Dark & Light Themes:** Neon2 Night & Light mode with collapsible sidebar and native modal/toast dialogs.

## 🚀 Quick Start (Docker Pull from GitHub)

Pull the pre-built multi-arch image (`amd64` / `arm64`) directly from GitHub Container Registry:

```bash
docker pull ghcr.io/calz-openslops/opennetwork:latest
```

Run directly with `docker run`:
```bash
docker run -d \
  --name opennetwork-monitor \
  -p 8014:8014 \
  -v ./data:/app/data \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  --restart unless-stopped \
  ghcr.io/calz-openslops/opennetwork:latest
```

Or with Docker Compose (`docker-compose.yml`):
```yaml
services:
  opennetwork-monitor:
    image: ghcr.io/calz-openslops/opennetwork:latest
    container_name: opennetwork-monitor
    ports:
      - "8014:8014"
    volumes:
      - ./data:/app/data
      # Read-only Docker socket access (required for local Docker Container monitoring in Tool 2)
      - /var/run/docker.sock:/var/run/docker.sock:ro
    restart: unless-stopped
```

> **Docker Socket Note:** Mounting `/var/run/docker.sock:/var/run/docker.sock:ro` is required to browse and monitor local Docker containers via **Tool 2 (Device Monitor)**. If you only use ICMP ping or monitor remote Docker hosts over HTTP/TCP (e.g. `http://<host>:2375`), you can omit this mount.

```bash
docker compose up -d
```

To build locally from source instead:
```bash
docker compose up -d --build
```

Once running, access the dashboard at `http://<your-server-ip>:8014`.

## 🔐 Default Login

* **User:** `admin`
* **Password:** `opennetwork`

> Note: Change the default password after your first login in **General Settings → User Access**.

## ⚙️ Configuration Guide

1. **Bandwidth Monitor (Tool 1):** Go to **Bandwidth Monitor → Settings** to add a host, choose **SNMP v2c** or **SNMP v3**, pick a **Device Template** (or `Auto-Detect`), click **Test Connection**, save, and enable monitoring on the discovered interfaces.
2. **Device Monitor (Tool 2):** Go to **Device Monitor → Settings** to add **ICMP Ping** hosts or **Docker Containers** (local `/var/run/docker.sock` or remote HTTP/TCP), organize them into **Groups**, and choose per-group alert policies.
3. **Notifications & Retention:** Go to **General Settings** to configure Telegram or Mattermost webhooks, data retention policy, and users.

## 🛠️ Local Development

Backend (Go):
```bash
cd backend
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
* **Go** — Backend API, SNMP v2c/v3 polling, device templates, and ICMP ping engine.
* **Vue.js 3 + Tailwind CSS + ApexCharts** — Frontend dashboard.
* **SQLite** — Embedded database.
