# Decisions

Append-only log. To change a decision, add a new entry and mark the old one "Superseded by D<n>"; never rewrite history. Statuses: Accepted, Proposed, Superseded.

Entry format: **Context** (why it came up), **Decision**, **Consequences**.

---

## D1. Hexagonal modular monolith
Status: Accepted, 2026-12-21
- **Context:** Badr is meant to be a low-level-design reference that talks to a database, later a cache and other services, with modules that could be extracted.
- **Decision:** One Go process. Modules under `internal/modules/<m>` with domain, use cases and outports; adapters outside modules; `boot/` as the composition root. Layout and naming mirror a reference hexagonal Go repo, without its weaknesses.
- **Consequences:** More folders and interfaces than a flat service. In return, the domain is testable without infrastructure and modules can be extracted.

## D2. Fiber v2 as the HTTP framework
Status: Accepted, 2026-12-21
- **Context:** The owner asked for the same HTTP library as the reference repo.
- **Decision:** Fiber v2.52.9, confined to the inbound HTTP adapter, `boot/api.go` and `cmd/api.go`.
- **Consequences:** Built on fasthttp, not `net/http`, so standard `net/http` middleware does not plug in directly. Fiber v2 is being phased out in favour of v3; a later upgrade touches only the files above.

## D3. gorm only inside Postgres adapters
Status: Accepted, 2026-12-21
- **Context:** The reference repo leaks `*gorm.DB` into its domain and ports.
- **Decision:** gorm and the Postgres driver are used only in `internal/adapters/out/postgres` and wired in `boot/`. Domain and outports use plain entities.
- **Consequences:** Repositories map between gorm records and entities. The database library can be replaced without touching modules.

## D4. A schema and a migrations folder per module
Status: Accepted, 2026-12-21
- **Context:** Modules should be extractable with their data, but one database is enough for now.
- **Decision:** Each module owns a Postgres schema (`users`, `nicknames`) and a folder `migrations/<module>/` with its own history table `schema_migrations_<module>`. Tables are schema-qualified in gorm models.
- **Consequences:** Cross-module joins are forbidden by convention. One shared connection and DB user mean Postgres does not enforce the boundary; separate roles come at extraction.

## D5. Migrations run in separate containers
Status: Accepted, 2026-12-21
- **Context:** The reference repo runs migrations in the app's start command and installs `migrate@latest` in the image.
- **Decision:** One-shot `migrate/migrate:v4.18.3` containers per module in Docker Compose; the app starts only after both succeed.
- **Consequences:** The app image has no migration tooling and starts faster; running the app outside Compose requires migrating manually.

## D6. Modules talk through consumer-defined ports and a seam adapter
Status: Accepted, 2026-12-21
- **Context:** `users` needs nicknames from another module, which may become a remote service.
- **Decision:** `users` defines `NicknameProvider`; `adapters/out/nicknamesclient` implements it by calling the nicknames use case in-process. The port is batch-shaped (`RandomNicknames(ctx, count)`) to avoid N calls across a future network boundary.
- **Consequences:** Extraction means swapping one adapter for an HTTP client. No module imports another.

## D7. Degrade gracefully when nicknames are unavailable
Status: Accepted, 2026-12-21
- **Context:** Nicknames are decoration, not core data.
- **Decision:** If the nicknames call fails or returns the wrong count, `users` logs a warning and returns plain names with 200.
- **Consequences:** Clients cannot tell a degraded response from a normal one except by the missing nickname. Revisit if nicknames become important.

## D8. HTTP API is the only entry point
Status: Accepted, 2026-12-21
- **Context:** The owner wanted a simpler project; the CLI hello command was redundant.
- **Decision:** `main.go` only starts the API. No CLI commands.
- **Consequences:** One-off tasks (migrations, seeds) run through containers or tools, not app subcommands.

## D9. API documentation tooling deferred
Status: Accepted, 2026-12-21
- **Context:** Huma, oapi-codegen and Swagger were tried and removed to keep the code lean.
- **Decision:** No OpenAPI or doc-generation code until the owner decides how to organize it. The API is described by hand in `docs/architecture.md`.
- **Consequences:** The hand-written table can drift; it is small. Whatever returns later should be generated from or checked against the code.

## D10. Multi-stage, non-root container image
Status: Accepted, 2026-12-21
- **Context:** The reference Dockerfile is single-stage, runs as root, and has no `.dockerignore`.
- **Decision:** Build in `golang:1.26-alpine`, run on `alpine:3.22` as a non-root user, with a `.dockerignore`.
- **Consequences:** Small image and reduced privileges. Base image tags are not digest-pinned yet.

## D11. Observability with OpenTelemetry and the Grafana LGTM stack
Status: Proposed, 2026-12-21
- **Context:** The owner wants metrics, traces and logs, a Grafana dashboard, trace viewing and correlation IDs, running locally and later in the cloud.
- **Decision (agreed so far):** OpenTelemetry SDK exporting OTLP to `grafana/otel-lgtm` (Grafana, Tempo, Loki, Prometheus, collector) in Compose. A `monitoring` module defines ports; an OTel adapter implements them; `boot/` wraps use cases in tracing and metrics decorators so modules never import OTel. HTTP gets `otelfiber`. Logs are `slog` with trace IDs.
- **Open:** how logs reach Loki: direct OTLP from the app (recommended: works with `go run`, one pipeline, uses the newer Go logs SDK) or stdout plus Alloy.
- **Consequences:** Decide the log path before implementing; update this entry to Accepted when built.
