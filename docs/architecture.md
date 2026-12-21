# Architecture

Status: current as of the `users` + `nicknames` modules. Source of truth for structure; update it with the code.

## Shape

A modular monolith in Go: one process, one Postgres database, several modules that could later become separate services. Hexagonal architecture inside each module:

- **Domain** (`internal/modules/<m>/domain`): entities, business rules, and outports (interfaces the domain needs). No framework or driver types.
- **Use cases** (`internal/modules/<m>/usecases`): one file per use case, orchestration only.
- **Inbound adapters** (`internal/adapters/in/http`): Fiber routes and handlers that call use cases.
- **Outbound adapters** (`internal/adapters/out`): Postgres repositories (gorm) and the seam adapter between modules.
- **`boot/`**: the only place that builds concrete objects and wires them together.

## Modules

| Module | Purpose | Owns schema | Outports it defines | Calls |
|---|---|---|---|---|
| `users` | Lists users and presents them as "Name is Nickname" | `users` (table `users.users`) | `UsersRepository`, `NicknameProvider` | `nicknames`, through `NicknameProvider` |
| `nicknames` | Supplies random nicknames | `nicknames` (table `nicknames.nicknames`) | `NicknamesRepository` | none |

`users` never imports `nicknames`. The seam adapter `internal/adapters/out/nicknamesclient` implements `users`' `NicknameProvider` by calling the nicknames use case in-process.

## Request flow: `GET /v1/users`

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP handler (Fiber)
    participant U as ListUsers use case
    participant S as users domain service
    participant R as users repository (Postgres)
    participant N as nicknamesclient (seam)
    participant NU as nicknames use case + service
    participant NR as nicknames repository (Postgres)

    C->>H: GET /v1/users
    H->>U: Execute(ctx)
    U->>S: ListUsers(ctx)
    S->>R: ListUsers(ctx)
    R-->>S: users (schema users)
    S->>N: RandomNicknames(ctx, count)
    N->>NU: Execute(ctx, count)
    NU->>NR: ListNicknames(ctx)
    NR-->>NU: nicknames (schema nicknames)
    NU-->>N: random picks, repeats allowed
    N-->>S: nickname strings
    S-->>U: users with nicknames
    U-->>H: users
    H-->>C: 200 {"users":[{"name":"Ada Lovelace is Elo"}]}
```

If nicknames fail or the table is empty, the users service logs a warning and returns users without nicknames (200, plain names). If users fail, the response is 500.

## HTTP API

| Method | Path | Success | Errors |
|---|---|---|---|
| GET | `/v1/users` | 200 `{"users":[{"name":"<Name> is <Nickname>"}]}` | 500 `{"error":"internal server error"}` |

No auth yet. Unknown routes return 404.

## Data

- One Postgres database (`badr`), schemas `users` and `nicknames`. Each module queries only its own schema.
- Migrations: `migrations/users/` and `migrations/nicknames/`, each tracked in its own table in `public` (`schema_migrations_users`, `schema_migrations_nicknames`), run by one-shot containers before the app starts.
- Both modules currently share one database connection and one database user, so the schema boundary is a convention, not enforced by Postgres. Separate roles come when a module is extracted.

## Extracting a module

To move `nicknames` into its own service: build its HTTP API from its use case, replace `nicknamesclient` with an HTTP client implementing the same `NicknameProvider`, and give it its own database user (and later its own database). `users` domain code does not change.

## Not built yet

Observability (metrics, traces, logs, correlation IDs), cache, authentication, tests, CI, API documentation. See `docs/decisions.md` for the status of each.
