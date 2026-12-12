# Sustainly

**Keep Open Source Growing.**

Sustainly is a Web3 open-source sponsorship platform connecting
open-source projects, developers, and sponsors.

Our goal is to make it easier for people to financially support
the open-source software they rely on.

## Project Principles

- Open-source first.
- GitHub repository as the initial project identity.
- Direct wallet-to-wallet sponsorship.
- Non-custodial payment model.
- Transparent on-chain sponsorship records.

## Technology Stack

| Component | Technology |
| --- | --- |
| Frontend | React, TypeScript, Vite |
| UI | Tailwind CSS |
| Backend | Go, Gin |
| Database | PostgreSQL |
| Smart Contracts | Solidity, Foundry |
| Blockchain | Base Sepolia |
| Toolchain | mise |
| Local Infrastructure | Docker Compose |

## Local Database

The local development environment uses PostgreSQL 18
through Docker Compose.

### Prerequisites

- Docker Engine
- Docker Compose v2

### Setup

Create your local environment file:

```bash
cp .env.example .env
```

Update `POSTGRES_PASSWORD` in `.env` with a local password.

Start PostgreSQL:

```bash
docker compose up -d --wait
```

Check the database status:

```bash
docker compose ps
```

Connect to PostgreSQL:

```bash
docker compose exec postgres \
  psql -U sustainly -d sustainly
```

### Stop

Stop the database container:

```bash
docker compose down
```

The database volume is preserved, so data remains available
when the container is started again.

### Reset

To remove the database container and all persisted database data:

```bash
docker compose down -v
```

**Warning** This permanently deletes the local PostgreSQL data volume.

## Repository Structure

```text
sustainly/
├── .github/
│   └── workflows/
├── backend/
├── contracts/
├── docs/
├── frontend/
├── AGENTS.md
├── mise.toml
└── README.md
```

## Development Status

Sustainly is under active development.

The initial development phase focuses on repository setup,
development tooling, application foundations, and CI.

## License

To be determined.
