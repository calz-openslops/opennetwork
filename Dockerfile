# --- STAGE 1: Build the Vue Frontend ---
FROM node:20-alpine AS frontend-builder
WORKDIR /frontend

COPY frontend/package*.json ./
RUN npm install

COPY frontend/ ./
RUN npm run build

# --- STAGE 2: Build the Go Backend (Pure Go, no CGo/SQLite) ---
FROM golang:1.26-alpine AS backend-builder
WORKDIR /backend

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /app/opennetwork-app ./cmd/opennetwork/main.go

# --- STAGE 3: Final Lightweight Production Runner ---
FROM alpine:latest
LABEL org.opencontainers.image.source="https://github.com/calz-openslops/opennetwork"
LABEL org.opencontainers.image.description="opennetwork — Self-hosted Network Bandwidth, Device & Log Monitoring Suite"
LABEL org.opencontainers.image.licenses="MIT"
# iputils provides the ping binary used by Device Monitor (Tool 2) & Ping Performance (Tool 3)
# ca-certificates is needed for HTTPS speedtests, webhooks & probes
RUN apk add --no-cache ca-certificates iputils tzdata
WORKDIR /app

COPY --from=backend-builder /app/opennetwork-app .
COPY --from=frontend-builder /frontend/dist ./dist

EXPOSE 8014
EXPOSE 5514/udp
EXPOSE 5514/tcp

CMD ["./opennetwork-app"]
