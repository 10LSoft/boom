# 💥 Boom

**HTTP microservice generator for Go, powered by a single YAML file.**

Boom turns an entity definition (`foundations.yaml`) into an idiomatic Go microservice — `cmd/` + `internal/` layout, REST CRUD, tests, health checks, graceful shutdown, and support for `stdlib` or `chi`, with in-memory or PostgreSQL persistence.

> Free and open-source software. Contributions welcome.

**Other languages:** [Português (README.md)](README.md)

**Documentation:** [June 2026 Roadmap — implemented changes](docs/roadmap-june-2026.md)

---

## Why Boom?

Bootstrapping a microservice means repetitive boilerplate: structs, routes, handlers, repository, wiring, tests, and server configuration. Boom automates that with **explicit code aligned with Go community standards**, so you can focus on business logic.

**Two commands to a working HTTP service:**

```bash
go run . new users
go run . exec users
cd users && go mod tidy && go run ./cmd/server
```

---

## Requirements

- [Go](https://go.dev/dl/) **1.26+**

---

## Installation

Clone the repository:

```bash
git clone https://github.com/10LSoft/boom.git
cd boom
go build -o boom .
```

Optional global install:

```bash
go install .
# boom new users
# boom exec users
```

---

## Quick Start

### 1. Create a new app

```bash
go run . new users
```

This creates a `users/` folder with a default `foundations.yaml`:

```yaml
# Central configuration file for app: users
module: github.com/example/users
entity: Users
router: std
storage: memory
id_field: id
fields:
  - name: id
    type: int
  - name: name
    type: string
  - name: email
    type: string
```

### 2. Customize the configuration

Edit `users/foundations.yaml` — set entity, fields, router (`std` or `chi`), and storage (`memory` or `postgres`).

### 3. Generate the microservice

```bash
go run . exec users
```

Generated structure in `users/`:

```
users/
├── cmd/server/main.go          # Wiring, routes, graceful shutdown
├── internal/
│   ├── config/config.go        # Env-based config (PORT, LOG_LEVEL...)
│   ├── domain/                 # Entity and domain errors
│   ├── repository/             # memory.go or postgres.go
│   ├── service/                # Business logic + tests
│   └── handler/                # HTTP handlers + tests + health
├── go.mod
├── Makefile
├── Dockerfile
└── migrations/001_init.sql     # only with storage: postgres
```

### 4. Run and test

```bash
cd users
go mod tidy
go test ./...
go run ./cmd/server
```

Test the endpoints (`Users` entity → `/users` route):

```bash
# Health checks
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz

# List records (empty initially)
curl http://localhost:8080/users

# Create a record (auto-generated id for int)
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Ana", "email": "ana@example.com"}'

# Get, update, and delete
curl http://localhost:8080/users/1
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Ana Silva", "email": "ana.silva@example.com"}'
curl -X DELETE http://localhost:8080/users/1
```

---

## Commands

| Command | Description |
|---------|-------------|
| `go run . new <app>` | Create app folder with `foundations.yaml` |
| `go run . exec <app>` | Validate YAML and generate the microservice |

---

## `foundations.yaml` format

```yaml
module: github.com/acme/users-svc   # optional; default: github.com/example/{app}
entity: User                        # PascalCase recommended
router: std                         # std | chi
storage: memory                     # memory | postgres
id_field: id                        # optional; default: "id" field or heuristic
fields:
  - name: id
    type: int                       # int, int64, string, bool, float64, time.Time
  - name: name
    type: string
  - name: email
    type: string
```

| Field | Description |
|-------|-------------|
| `module` | Generated Go module path |
| `entity` | Struct and function names (`UserHandler`, `UserService`, etc.) |
| `router` | `std` = `net/http` ServeMux (Go 1.22+); `chi` = go-chi/chi/v5 |
| `storage` | `memory` = in-memory repo; `postgres` = database/sql + pgx |
| `id_field` | Identifier field used in `/{entity}/{id}` routes |
| `fields` | Entity fields with valid Go types |

The HTTP route uses the lowercase entity name (`User` → `/user`).

### Environment variables (generated app)

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `LOG_LEVEL` | `info` | Log level (`debug`, `info`, `warn`, `error`) |
| `DATABASE_URL` | *(postgres)* | PostgreSQL connection string |

---

## Generated endpoints

| Method | Route | Description |
|--------|-------|-------------|
| `GET` | `/healthz` | Liveness probe |
| `GET` | `/readyz` | Readiness probe |
| `GET` | `/{entity}` | List (pagination via `?limit=` and `?offset=`) |
| `POST` | `/{entity}` | Create |
| `GET` | `/{entity}/{id}` | Get by ID |
| `PUT` | `/{entity}/{id}` | Update |
| `DELETE` | `/{entity}/{id}` | Delete |

Success responses: `{"data": ...}`. Errors: `{"error": {"code": "...", "message": "..."}}`.

---

## Boom architecture (CLI)

```
boom/
├── main.go
├── cmd/                        # CLI commands (new, exec)
├── internal/
│   ├── model/                  # Field, Foundations
│   ├── parser/                 # YAML reader
│   ├── validator/              # foundations.yaml validation
│   ├── scaffold/               # Initial app scaffolding
│   ├── generator/              # Generation orchestration
│   └── template/               # ViewModel and template execution
└── templates/                  # Embedded templates (.tmpl)
    ├── common/                 # domain, service, config, Dockerfile...
    ├── std/                    # net/http ServeMux
    ├── chi/                    # go-chi router
    ├── memory/                 # In-memory repository
    └── postgres/               # PostgreSQL repository + migration
```

---

## Generated microservice architecture

```
HTTP Request
    → handler     (decode JSON, parse ID, encode response)
    → service     (business logic, context.Context)
    → repository  (persistence: memory or postgres)
    → domain      (structs and errors: ErrNotFound, ErrConflict)
```

- **Zero mutable globals** — explicit wiring in `cmd/server/main.go`
- **Repository interface** defined by the consumer in `internal/service`
- **Table-driven tests** generated for service and handler

---

## Customizing Templates

Files in `templates/` control the generated output. To change behavior (middleware, ports, validation), edit the `.tmpl` files and regenerate:

```bash
go build .
go run . exec users
```

> **Note:** Generated files in the app folder are overwritten when you run `exec` again. Keep customizations in Boom's templates.

---

## Contributing

Contributions are welcome — issues, suggestions, and pull requests.

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

---

## Roadmap

Completed items (June 2026) are documented in [docs/roadmap-june-2026.md](docs/roadmap-june-2026.md).

Up next:

- [ ] Golden-file tests for the generator
- [ ] CLI flags support (`--force`, `--port`, `--output`)
- [ ] OpenAPI spec generated from YAML
- [ ] Cobra integration for subcommands and auto-generated help
- [ ] Integrated migration tooling (`goose`, `migrate`)

---

## License

This project is **free and open-source software**, released under the [MIT License](LICENSE).

You may use, modify, and distribute it freely, including in commercial projects, as long as you retain the copyright notice.

---

## Authors

Built by [10LSoft](https://github.com/10LSoft).

If Boom helped you, consider giving the repo a ⭐!
