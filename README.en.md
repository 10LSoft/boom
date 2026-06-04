# 💥 Boom

**HTTP microservice generator for Go, powered by a single YAML file.**

Boom turns a simple entity definition (`foundations.yaml`) into a working microservice — typed struct, in-memory repository, REST handlers, and an HTTP server ready to run.

> Free and open-source software. Contributions welcome.

**Other languages:** [Português (README.md)](README.md)

**Documentation:** [June 2026 Roadmap — implemented changes](docs/roadmap-june-2026.md)

---

## Why Boom?

Bootstrapping a microservice means repetitive boilerplate: structs, routes, handlers, server wiring. Boom automates that so you can focus on business logic.

**Two commands to a working HTTP service:**

```bash
go run . new users
go run . exec users
cd users && go run .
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
entity: Users
fields:
  - name: id
    type: int
  - name: name
    type: string
  - name: email
    type: string
```

### 2. Customize the entity

Edit `users/foundations.yaml` — set the entity name and fields your microservice should expose.

### 3. Generate the microservice

```bash
go run . exec users
```

Generated files in `users/`:

| File            | Description                                   |
|-----------------|-----------------------------------------------|
| `entity.go`     | Entity struct with JSON tags                  |
| `repository.go` | In-memory persistence (`Create`, `GetAll`)    |
| `handler.go`    | REST endpoints (GET and POST)                 |
| `main.go`       | HTTP server on port `:8080`                   |

### 4. Run

```bash
cd users && go run .
```

Test the endpoints:

```bash
# List records (empty initially)
curl http://localhost:8080/users

# Create a record
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "name": "Ana", "email": "ana@example.com"}'
```

---

## Commands

| Command               | Description                              |
|-----------------------|------------------------------------------|
| `go run . new <app>`  | Create app folder with `foundations.yaml` |
| `go run . exec <app>` | Generate microservice from YAML          |

---

## `foundations.yaml` format

```yaml
entity: Product          # Entity name (PascalCase recommended)
fields:
  - name: id             # Field name (snake_case)
    type: int            # Go type: int, string, float64, bool, etc.
  - name: name
    type: string
  - name: price
    type: float64
```

The `entity` field defines the generated struct name and related functions (`ProductHandler`, `ProductRepository`, etc.). The HTTP route uses the lowercase entity name (`/product`).

---

## Project Architecture

```
boom/
├── main.go                 # Entrypoint
├── cmd/                    # CLI commands (new, exec)
├── internal/
│   ├── model/              # Shared types (Field, Foundations)
│   ├── parser/             # foundations.yaml reader
│   ├── scaffold/           # Initial app scaffolding
│   ├── generator/          # Code generation orchestration
│   └── template/           # Template helpers and execution
└── templates/              # Embedded Go templates (.tmpl)
    ├── entity.tmpl
    ├── repository.tmpl
    ├── handler.tmpl
    └── main.tmpl
```

Templates live in separate `.tmpl` files — customize them to match your project's conventions.

---

## Customizing Templates

Files in `templates/` control the generated output. To change default microservice behavior (e.g. add middleware, change the port, or add validation), edit the `.tmpl` files and rebuild Boom:

```bash
go build .
go run . exec users   # regenerate with updated templates
```

> **Note:** Generated files inside the app folder (`users/`, etc.) are overwritten when you run `exec` again. Keep customizations in Boom's templates or in layers separate from generated code.

---

## Contributing

Contributions are welcome — issues, suggestions, and pull requests.

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

---

## Roadmap

Completed items (June 2026) are documented in [docs/roadmap-june-2026.md](docs/roadmap-june-2026.md), including idiomatic layout, REST CRUD, `std`/`chi` router, YAML validation, generated tests, Docker/Makefile, and PostgreSQL.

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
