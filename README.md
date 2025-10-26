# Payments Microservice

A high-performance and consistent **Payments Service** built with **Golang**, **PostgreSQL**, **Redis**, and **TigerBeetle**, designed to handle **user accounts, deposits, and transfers** with strict guarantees of **idempotency**, **consistency**, and **concurrency safety**.

---

## Overview

The **Payments Service** manages users, accounts, deposits, and transfers.  
It ensures that balances in the system are **strongly consistent** between:
- **PostgreSQL** (for persistence)
- **Redis** (for caching)
- **TigerBeetle** (for distributed ledger integrity)

### Core Features
- Create users and accounts
- Deposit funds (idempotent)
- Transfer funds between accounts (atomic and concurrent-safe)
- Retrieve balances (cached + consistent)
- Paginated transaction history
- Simple API key authentication
- Optional observability (logging, metrics)

---

## Architecture

            ┌────────────────────┐
            │     REST Client     │
            └─────────┬───────────┘
                      │
                (HTTP + JSON)
                      │
        ┌─────────────┴──────────────┐
        │       Payments Service     │
        │  (Golang + Gin Framework)  │
        ├─────────────┬──────────────┤
        │              │              │
┌─────▼─────┐  ┌────▼────┐   ┌─────▼──────┐
│ PostgreSQL │  │  Redis  │   │ TigerBeetle│
│   Storage  │  │  Cache  │   │ Ledger Sys │
└────────────┘  └─────────┘   └────────────┘



- **PostgreSQL** → source of truth for user & account metadata.
- **Redis** → cache balances for high read performance (TTL-based).
- **TigerBeetle** → high-speed double-entry ledger for financial correctness.

---

## Technologies Used

| Component | Technology              |
|------------|-------------------------|
| Language | Go 1.22+                |
| Web Framework | Gin                     |
| Database | PostgreSQL 16           |
| Cache | Redis 7                 |
| Ledger | TigerBeetle v0.16       |
| Auth | X-API-KEY Header        |
| Documentation | Swagger       |
| Containerization | Docker & Docker Compose |
| ORM | GORM                    |
| Config Management | ENV + Viper             |

---

## Setup & Running

### Clone the repository

```bash
git clone https://github.com/sajjadpld/payments.git
cd payments
```

### Configure environment

Copy example config files:

```bash
cp .env.example .env
```

Edit values for your local environment:

- PostgreSQL DSN
- Redis address
- TigerBeetle host
- Swagger settings

### Run with Docker Compose

```bash
docker-compose up -d --build
```

This spins up:

- payments-service
- postgres
- redis
- tigerbeetle

### Run manually (without Docker)

```bash
go mod tidy
go run main.go
```

---

## Design Decisions

### Idempotency
Each deposit and transfer has a unique reference ID.

If the same reference is submitted again, the operation is ignored, ensuring no double credit.


### Concurrency
Concurrent transfers are handled with transactional locks and TigerBeetle ledger consistency, preventing double-spend.

### Consistency
- TigerBeetle ledger is the single source of truth for movements.
- PostgreSQL reflects current state.
- Redis cache is refreshed after each update and expires automatically.

### Caching
- Balances cached for 30s.
- Cache invalidated after deposits/transfers.


---

### Observability

- Structured logging via zap


---

### Future Improvements
- Implement job queue for async ledger syncing
- Add gRPC interface for internal services
- Enhance monitoring with Prometheus
- Improve distributed locking mechanism