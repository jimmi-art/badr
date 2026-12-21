# Runbook

## Start and stop

Run from the project root.

```bash
docker compose up --build        # foreground: db, migrations, app
docker compose up --build -d     # background
docker compose ps -a             # migrate-* containers show "exited 0"; that is normal
docker compose logs -f app       # follow app logs
docker compose down              # stop, keep database data
docker compose down -v           # stop and delete the database volume (migrations re-run next start)
```

Try it:

```bash
curl localhost:8080/v1/users
```

## Services (docker-compose.yml)

| Service | Image | Purpose |
|---|---|---|
| `db` | `postgres:16-alpine` | Postgres, database `badr`; healthcheck gates the others |
| `migrate-users` | `migrate/migrate:v4.18.3` | Applies `migrations/users`, then exits |
| `migrate-nicknames` | `migrate/migrate:v4.18.3` | Applies `migrations/nicknames`, then exits |
| `app` | built from `Dockerfile` | Badr API on container port 8080; starts after both migrations succeed |

## Ports

| What | Host port | Variable |
|---|---|---|
| API | 8080 | `APP_PORT` |
| Postgres | 5450 | `DB_HOST_PORT` |

If 8080 is busy: `fuser -k 8080/tcp`, or `APP_PORT=8081 docker compose up --build`.

## Connect a database client

| Field | Value |
|---|---|
| Host | `localhost` |
| Port | `5450` |
| Database | `badr` |
| User / password | `postgres` / `postgres` |
| SSL mode | `disable` |

```
postgres://postgres:postgres@localhost:5450/badr?sslmode=disable
```

Without a client: `docker compose exec db psql -U postgres -d badr`

Tables: `users.users`, `nicknames.nicknames`, plus `public.schema_migrations_users` and `public.schema_migrations_nicknames`. These credentials are local defaults only.

## Environment variables

App (read by `internal/adapters/config`):

| Variable | Default | Notes |
|---|---|---|
| `PORT` | `8080` | numeric, 1-65535 |
| `DB_HOST` | none | required |
| `DB_PORT` | `5432` | |
| `DB_USER` | none | required |
| `DB_PASSWORD` | none | required |
| `DB_NAME` | none | required |
| `DB_SSLMODE` | `disable` | |

Compose-level overrides: `DB_NAME` (default `badr`), `DB_USER`, `DB_PASSWORD` (default `postgres`), `APP_PORT`, `DB_HOST_PORT`. Changing the password after the volume exists has no effect until `docker compose down -v`.

## Add a migration

1. Create `migrations/<module>/NNNNNN_<name>.up.sql` and `.down.sql` (next number in that folder).
2. Keep it inside the module's schema.
3. `docker compose up --build`; the module's migrate container applies it.

## Troubleshooting

- **`address already in use` on 8080:** an old server is running; see Ports above.
- **App exits at start with a config error:** `DB_HOST`, `DB_USER`, `DB_PASSWORD` and `DB_NAME` are required outside Compose.
- **Endpoint returns plain names without nicknames:** the nicknames call failed or the table is empty; check `docker compose logs app` for the `nicknames unavailable` warning.
- **Compose warns that buildx is not installed:** harmless; the classic builder is used.
