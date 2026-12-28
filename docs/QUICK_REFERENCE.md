# Quick Reference Commands

## Orchestration (Docker Compose)

### Start entire stack
```bash
# Starts Consul, API Gateway, and all connected services
docker compose --file compose.yaml up --build -d
```

### Stop entire stack
```bash
docker compose --file compose.yaml down
```

### Stop entire stack and remove compose volumes
```bash
docker compose --file compose.yaml down -v
```

Database state lives in Neon and is not affected by `down -v`.

### Watch logs for all services
```bash
docker compose --file compose.yaml logs -f
```

## Shared Library & Protos

### Generate Go code from Protos
```bash
cd backend-services/shared
make protos
```

### Initialize Go Workspace (Monorepo)
```bash
# From the project root
go work init
go work use ./backend-services/*
```

## Go Development commands

### Install latest packages
```bash
# In any service or shared folder
go mod tidy
```

### Run specific service locally
```bash
# Make sure Consul is available and DB_URL points at your Neon database
# Run from the service directory
go run cmd/main.go
```

## Connectivity References

### Consul UI Dashboard
[http://localhost:8500](http://localhost:8500)

### API Gateway Port Mapping
Requests flow through `http://localhost:8080`

### PostgreSQL Configuration
Each service connects to its own Neon database through a full DSN:
`DB_URL=postgresql://user:password@host/<db_name>?sslmode=require`

### Compose DB override examples
```bash
# Override a single service DB DSN (example: billing-service)
export BILLING_DB_URL="postgresql://user:password@host/billingdb?sslmode=require"

docker compose --file compose.yaml up -d --build
```

The other services use `WEBSTORE_DB_URL`, `TSKMGT_DB_URL`, `APPOINTMENT_DB_URL`, and
`IAM_DB_URL`.
