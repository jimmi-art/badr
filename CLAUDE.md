# Badr

Go modular monolith following hexagonal architecture (ports and adapters). One HTTP API, one Postgres database, one schema per module. Read `docs/architecture.md` before changing structure.

## Run

```bash
docker compose up --build        # db, migrations, app on :8080
curl localhost:8080/v1/users
go vet ./... && gofmt -l .       # checks; gofmt must print nothing
```

More commands, ports and env vars: `docs/runbook.md`.

## Layout (follow it exactly)

```
main.go                  starts the API, nothing else
cmd/api.go               config, database, graceful shutdown
boot/                    composition root: the only place adapters are wired to modules
internal/adapters/
  config/                env-var config; returns errors, never panics
  in/http/               routes.go, handlers/<group>/, requests/, responses/, middleware/
  out/postgres/<module>/ model.go, repository.go (gorm lives here only)
  out/<name>client/      seam adapters between modules
internal/modules/<module>/
  domain/{entities,outports,errors}, services.go, service_impl.go
  usecases/              one file per use case: NewX + Execute(ctx, ...)
migrations/<module>/     golang-migrate files, one folder and schema per module
```

Create a folder only when it has a file. No empty placeholder folders.

## Rules

- Dependency direction: adapters -> use cases -> domain service -> outports. The domain imports no framework, ORM or driver (no Fiber, no gorm).
- Modules never import each other. A module that needs another defines a small outport (consumer-defined interface); a seam adapter in `adapters/out/<name>client/` implements it by calling the other module. Replacing that adapter with an HTTP client is how a module gets extracted.
- Each module owns its Postgres schema and queries only that schema, with schema-qualified table names. Migrations go in `migrations/<module>/`.
- `context.Context` is the first parameter of every port, service and use case.
- Inject sources of randomness and time; do not call `time.Now()` or `rand` in the domain.
- Errors are translated at the HTTP edge. Internal error text never reaches clients; clients get `{"error":"internal server error"}`.
- Never log sensitive request data or personal data.
- Fiber types stay in `internal/adapters/in/http`, `boot/api.go` and `cmd/api.go`.
- Keep interfaces small and defined by the consumer.

## Definition of done

Any change that touches a module, endpoint, schema, env var or architectural rule also updates the matching doc in the same change:

- structure, modules, flows -> `docs/architecture.md`
- a new or reversed decision -> new entry in `docs/decisions.md` (append, never rewrite history; mark the old one "superseded")
- commands, ports, env vars -> `docs/runbook.md`
- a repeated mistake -> add a rule to this file

## Owner preferences (do not undo unprompted)

- Leanest code: no tool, dependency or file until it earns its place.
- No CLI. The only entry point is the HTTP API.
- No API-documentation tooling (OpenAPI, Swagger, Huma, oapi-codegen) until the owner decides how to organize it.
- Tests were removed on request. Do not add them unprompted.
- Ask before pushing, publishing or changing GitHub settings.
