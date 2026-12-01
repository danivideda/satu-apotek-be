# satu-apotek-be

Backend for **Satu Apotek**

Built with **Go + Chi**, PostgreSQL, sqlc, and golang-migrate.

## Tech Stack

| Layer            | Choice                                                      |
| ---------------- | ----------------------------------------------------------- |
| Language         | Go 1.25.3                                                   |
| HTTP Router      | [Chi v5](https://github.com/go-chi/chi)                     |
| Database         | PostgreSQL 17                                               |
| Migrations       | [golang-migrate](https://github.com/golang-migrate/migrate) |
| Query generation | [sqlc](https://sqlc.dev)                                    |
| Auth             | Session cookies + CSRF (HMAC) + argon2id                    |
| Session cache    | [go-cache](https://github.com/patrickmn/go-cache)           |
| Live reload      | [Air](https://github.com/air-verse/air)                     |
| Task runner      | [Just](https://github.com/casey/just)                       |
| Env loading      | [direnv](https://direnv.net/docs/installation.html)         |

## Prerequisites

- **Go** 1.25.3+
- **Docker** + **Docker Compose**
- **direnv** ≥ 2.35
- **Just** ≥ 1.41

## Quick Start

```bash
# 1. Clone
git clone https://github.com/danivideda/satu-apotek-be.git
cd satu-apotek-be

# 2. Environment
cp .envrc.example .envrc
direnv allow .

# 3. Install project tools (migrate, sqlc, air) into ./bin
chmod +x bin/install_tools
./bin/install_tools

# 4. Start Postgres
docker compose up -d

# 5. Run migrations
just migrate-up

# 6. (Optional) Seed sample data
just seed

# 7. Start the API (live reload)
air
# or without air:
# go run ./cmd/api/*.go
```

The server listens on `http://localhost:8080` by default. Health check: `GET /v1/health`

## Environment Variables

All variables are loaded via direnv from `.envrc`.  
See `.envrc.example` for the full list.

> [!NOTE]
> All secret values are for **local development only**

| Variable                        | Purpose                                       |
| ------------------------------- | --------------------------------------------- |
| `ADDR`                          | HTTP listen address                           |
| `DATABASE_URL`                  | Postgres connection string (pgx)              |
| `MIGRATE_URL`                   | Same DB but with `pgx5://` scheme for migrate |
| `OWNER_SESSION_TTL`             | Owner session lifetime                        |
| `USER_SESSION_TTL`              | User session lifetime                         |
| `PHARMACY_SESSION_TTL`          | Pharmacy session lifetime                     |
| `CACHE_SESSION_TTL`             | In-memory cache TTL for sessions              |
| `CODE_TTL`                      | Pharmacy code lifetime                        |
| `CSRF_SECRET`                   | Secret used to sign CSRF tokens               |
| `RUN_JOB`                       | Enable background jobs                        |
| `CRON_DURATION_DEL_EXP_SESSION` | How often to clean expired sessions           |
| `CRON_DURATION_CLEAR_APTK_CODE` | How often to clear expired pharmacy codes     |

> [!NOTE]
> The JWT-related variables (`JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET`, `ACCESS_TTL`, `REFRESH_TTL`) still exist in `.envrc.example` but are currently unused. Auth is fully session + cookie based.

## Database

### Local Postgres (Docker Compose)

```bash
docker compose up -d          # starts postgres:17.6-alpine on :5432
docker compose down           # stop
docker compose down -v        # stop + wipe data volume
```

Credentials (from `compose.yaml`):

- DB: `satuapotek`
- User: `admin`
- Password: `adminpassword`

### Migrations

Migrations live in `cmd/migrate/migrations/` and are managed with the `migrate` CLI (installed by `./bin/install_tools`).

```bash
# Apply all pending migrations
just migrate-up

# Roll back the last migration
just migrate-down 1

# Check current version
just migrate-version

# Create a new sequential migration
just migrate-create add_something_table

# Force version (use with care)
just migrate-force 7
```

`just` recipes are defined in `.justfile`.

### Seed

Sample data is seeded via `cmd/seed/` (run after migrations).

```bash
just seed
# equivalent to: go run cmd/seed/*.go
```

What gets seeded:

| Entity                    | Details                                                                 |
| ------------------------- | ----------------------------------------------------------------------- |
| Owners                    | 2 owners (`seed1@gmail.com` / `seed2@gmail.com`, password `password123`) |
| Pharmacies                | Several pharmacies owned by the seed owners                             |
| Users                     | 2 users per pharmacy (`user1` / `user2`, password `123456`)             |
| Product categories        | OB / OK / OBT per pharmacy                                              |
| Product units             | Random mix of small / medium / large units per pharmacy                 |
| Products                  | ~50 products per pharmacy (from templates)                              |
| Product unit conversions  | Base unit → large unit conversion for each product                      |

Re-running the seeder on an already-seeded DB will fail on unique constraints (owners, usernames, etc.). Wipe the volume (`docker compose down -v`) and re-migrate if you need a clean seed.

### sqlc

SQL queries live in `internal/dbsqlc/queries/`.  
Schema is taken from the migration files.

```bash
# Regenerate Go code after changing queries or schema
sqlc generate
```

Config: `sqlc.yaml`.

## Development Workflow

1. Make schema changes → create migration with `just migrate-create ...`
2. Write / adjust SQL in `internal/dbsqlc/queries/`
3. `sqlc generate`
4. Implement repository / service / handler layers
5. `air` for hot reload while developing

### Useful commands

```bash
just                  # list all recipes
just migrate-up
just migrate-down 1
just migrate-version
just seed             # seed sample data (after migrate-up)

# Install / reinstall tools
./bin/install_tools
```

## Project Structure (high level)

```markdown
cmd/
├── api/     # HTTP server entrypoint
├── cron/    # background job runner
├── migrate/ # migration files
└── seed/    # database seeder (owners, pharmacies, users, products, …)
internal/
├── config/  # config loading
├── db/      # pgx connection helper
├── dbsqlc/  # generated sqlc code + raw queries
├── env/     # env helpers
├── http/
│   ├── cookie/     # Set-Cookie helpers
│   ├── csrf/       # CSRF HMAC
│   ├── handler/    # HTTP handlers
│   ├── middleware/ # auth, CSRF, guards
│   ├── jwt/        # leftover JWT helpers (currently unused)
│   └── json/       # response helpers
├── repository/     # data access + in-memory session cache
├── service/        # business logic (auth, session, product, …)
└── job/            # background jobs (gocron)
bin/                # local tool binaries
```

## Notes

- Auth uses **HttpOnly session cookies** + **CSRF cookies**. Sessions are stored in Postgres and cached in-memory.
- Background jobs (expired session cleanup, apotek code expiry) are controlled by `RUN_JOB=true` and the `CRON_DURATION_*` variables.
- Seed lives in `cmd/seed/` and is invoked with `just seed` (see Database → Seed above).
- Frontend CORS is currently allowed for `http://localhost:3000` and `http://localhost:4173`.
