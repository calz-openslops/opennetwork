# opennetwork - Network Bandwidth Monitor

**opennetwork** (part of the [openslops.com](https://openslops.com) product line) is a lightweight, self-hosted network bandwidth monitoring tool built with Go and Vue.js. It uses SNMP to poll your routers and switches, stores historical data in SQLite, and provides a sleek, customizable dashboard for visualization and alerting.

## ✨ Features

*   **Multi-Host Support:** Monitor multiple routers/switches simultaneously.
*   **SNMP v1, v2c, and v3 Support.**
*   **Real-time Dashboard:** Interactive charts showing download/upload speeds with Dark & Light theme support.
*   **Customize Trigger:** Free custom alerts to webhooks (Telegram & Mattermost) for high bandwidth usage.
*   **Per-User Persistent Layouts:** Each user account can customize their dashboard grid, time ranges, and monitored interfaces. These settings are saved securely to the database and load on any device.
*   **Telegram & Mattermost Alerts:** Configure custom thresholds and durations to receive alert and recovery notifications directly.
*   **Docker Ready:** Easy deployment using Docker and Docker Compose.
*   **Data Retention:** Configurable database purging to keep your SQLite file small.

## 🚀 Quick Start (Docker)

Open your terminal and run:
```bash
mkdir opennetwork
cd opennetwork

# Pull or build the image
docker compose up -d --build
```

Or run directly with `docker run`:
```bash
docker run -d \
  --name opennetwork-monitor \
  -p 8014:8014 \
  -v ./data:/app/data \
  --restart unless-stopped \
  opennetwork:latest
```

Once running, access the dashboard at `http://<your-server-ip>:8014`.

### Alternative: Docker Compose
```yaml
services:
  opennetwork-monitor:
    build: .
    container_name: opennetwork-monitor
    ports:
      - "8014:8014"
    volumes:
      - ./data:/app/data
    restart: unless-stopped
```

```bash
docker compose up -d
```

## 🔐 Default Login

User: `admin`

Pass: `opennetwork`

> Note: Please change the default password after your first login.

## ⚙️ Configuration Guide

### Adding Hosts and Interfaces
1. Navigate to the **Settings** tab.
2. Add a new Host with its IP address and SNMP Community String.
3. Once added, the system will automatically discover its interfaces.
4. Enable monitoring on the specific interfaces you want to track.

### SNMP v3 Support Trick
opennetwork uses a custom prefix to detect SNMP v3 authentication.

- For SNMP v2c or v1, simply enter your community string (e.g., `public`).
- For SNMP v3, enter `v3:` followed by your SNMP v3 Username in the Community String box.

Example: `v3:myv3username`

(Note: This implementation currently uses NoAuthNoPriv security level).

### Webhook Alerts
Go to **Settings -> Webhook Integration** to configure Telegram (Bot Token and Chat ID) or Mattermost (Webhook URL).

Go to **Settings -> Alert Rules** to create rules based on Host, Port, Direction (Upload/Download), and Thresholds (Mbps).

## 🛠️ Local Development

If you want to build the project from source:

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
* **Go** - Backend logic, SNMP polling, and API.
* **Vue.js 3** - Frontend framework.
* **SQLite** - Embedded database.
