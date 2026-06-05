# 💥 Boom

**Gerador de microsserviços HTTP em Go a partir de um arquivo YAML.**

O Boom transforma uma definição de entidade (`foundations.yaml`) em um microsserviço Go idiomático — layout `cmd/` + `internal/`, CRUD REST, testes, health checks, graceful shutdown e suporte a `stdlib` ou `chi`, com persistência em memória ou PostgreSQL.

> Software livre. Contribuições são bem-vindas.

**Outros idiomas:** [English (README.en.md)](README.en.md)

**Documentação:** [Roadmap Junho 2026 — alterações implementadas](docs/roadmap-june-2026.md)

---

## Por que usar o Boom?

Criar a estrutura inicial de um microsserviço envolve código repetitivo: structs, rotas, handlers, repositório, wiring, testes e configuração de servidor. O Boom automatiza esse boilerplate com código **explícito e alinhado aos padrões da comunidade Go**, para que você foque na lógica de negócio.

**Em dois comandos você tem um serviço HTTP funcional:**

```bash
go run . new users
go run . exec users
cd users && go mod tidy && go run ./cmd/server
```

---

## Requisitos

- [Go](https://go.dev/dl/) **1.26+**

---

## Instalação

Clone o repositório:

```bash
git clone https://github.com/10LSoft/boom.git
cd boom
go build -o boom .
```

Opcionalmente, instale globalmente:

```bash
go install .
# boom new users
# boom exec users
```

---

## Uso rápido

### 1. Criar um novo app

```bash
go run . new users
```

Isso cria a pasta `users/` com um `foundations.yaml` padrão:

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

### 2. Personalizar a configuração

Edite `users/foundations.yaml` — defina entidade, campos, router (`std` ou `chi`) e storage (`memory` ou `postgres`).

### 3. Gerar o microsserviço

```bash
go run . exec users
```

Estrutura gerada em `users/`:

```
users/
├── cmd/server/main.go          # Wiring, rotas, graceful shutdown
├── internal/
│   ├── config/config.go        # Config via env (PORT, LOG_LEVEL...)
│   ├── domain/                 # Entidade e erros de domínio
│   ├── repository/             # memory.go ou postgres.go
│   ├── service/                # Regras de negócio + testes
│   └── handler/                # HTTP handlers + testes + health
├── go.mod
├── Makefile
├── Dockerfile
└── migrations/001_init.sql     # apenas com storage: postgres
```

### 4. Executar e testar

```bash
cd users
go mod tidy
go test ./...
go run ./cmd/server
```

Teste os endpoints (entidade `Users` → rota `/users`):

```bash
# Health checks
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz

# Listar registros (inicialmente vazio)
curl http://localhost:8080/users

# Criar um registro (id auto-gerado para int)
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Ana", "email": "ana@example.com"}'

# Buscar, atualizar e remover
curl http://localhost:8080/users/1
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Ana Silva", "email": "ana.silva@example.com"}'
curl -X DELETE http://localhost:8080/users/1
```

---

## Comandos

| Comando | Descrição |
|---------|-----------|
| `go run . new <app>` | Cria a pasta do app com `foundations.yaml` |
| `go run . exec <app>` | Valida o YAML e gera o microsserviço |

---

## Formato do `foundations.yaml`

```yaml
module: github.com/acme/users-svc   # opcional; padrão: github.com/example/{app}
entity: User                        # PascalCase recomendado
router: std                         # std | chi
storage: memory                     # memory | postgres
id_field: id                        # opcional; padrão: campo "id" ou heurística
fields:
  - name: id
    type: int                       # int, int64, string, bool, float64, time.Time
  - name: name
    type: string
  - name: email
    type: string
```

| Campo | Descrição |
|-------|-----------|
| `module` | Caminho do módulo Go gerado |
| `entity` | Nome da struct e das funções (`UserHandler`, `UserService`, etc.) |
| `router` | `std` = `net/http` ServeMux (Go 1.22+); `chi` = go-chi/chi/v5 |
| `storage` | `memory` = repositório em memória; `postgres` = database/sql + pgx |
| `id_field` | Campo usado como identificador nas rotas `/{entity}/{id}` |
| `fields` | Campos da entidade com tipos Go válidos |

A rota HTTP usa o nome da entidade em minúsculas (`User` → `/user`).

### Variáveis de ambiente (app gerado)

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `PORT` | `8080` | Porta do servidor |
| `LOG_LEVEL` | `info` | Nível de log (`debug`, `info`, `warn`, `error`) |
| `DATABASE_URL` | *(postgres)* | Connection string PostgreSQL |

---

## Endpoints gerados

| Método | Rota | Descrição |
|--------|------|-----------|
| `GET` | `/healthz` | Liveness probe |
| `GET` | `/readyz` | Readiness probe |
| `GET` | `/{entity}` | Listar (paginação via `?limit=` e `?offset=`) |
| `POST` | `/{entity}` | Criar |
| `GET` | `/{entity}/{id}` | Buscar por ID |
| `PUT` | `/{entity}/{id}` | Atualizar |
| `DELETE` | `/{entity}/{id}` | Remover |

Respostas de sucesso: `{"data": ...}`. Erros: `{"error": {"code": "...", "message": "..."}}`.

---

## Arquitetura do Boom (CLI)

```
boom/
├── main.go
├── cmd/                        # Comandos CLI (new, exec)
├── internal/
│   ├── model/                  # Field, Foundations
│   ├── parser/                 # Leitura do YAML
│   ├── validator/              # Validação do foundations.yaml
│   ├── scaffold/               # Criação inicial do app
│   ├── generator/              # Orquestração da geração
│   └── template/               # ViewModel e execução de templates
└── templates/                  # Templates embarcados (.tmpl)
    ├── common/                 # domain, service, config, Dockerfile...
    ├── std/                    # net/http ServeMux
    ├── chi/                    # go-chi router
    ├── memory/                 # Repositório em memória
    └── postgres/               # Repositório PostgreSQL + migration
```

---

## Arquitetura do microsserviço gerado

```
HTTP Request
    → handler     (decode JSON, parse ID, encode resposta)
    → service     (regras de negócio, context.Context)
    → repository  (persistência: memory ou postgres)
    → domain      (structs e erros: ErrNotFound, ErrConflict)
```

- **Zero globals mutáveis** — wiring explícito em `cmd/server/main.go`
- **Interface de repositório** definida pelo consumidor em `internal/service`
- **Testes table-driven** gerados para service e handler

---

## Personalizando os templates

Os templates em `templates/` controlam o código gerado. Para alterar comportamento (middleware, portas, validações), edite os `.tmpl` e regenere:

```bash
go build .
go run . exec users
```

> **Nota:** arquivos gerados na pasta do app são sobrescritos ao rodar `exec` novamente. Mantenha customizações nos templates do Boom.

---

## Contribuindo

Contribuições são bem-vindas — issues, sugestões e pull requests.

Consulte o guia completo em [CONTRIBUTING.md](CONTRIBUTING.md).

---

## Roadmap

Itens concluídos em junho/2026 estão documentados em [docs/roadmap-june-2026.md](docs/roadmap-june-2026.md).

Próximos passos:

- [ ] Testes golden para o generator
- [ ] Suporte a flags CLI (`--force`, `--port`, `--output`)
- [ ] OpenAPI spec gerada a partir do YAML
- [ ] Integração com Cobra para subcomandos e help automático
- [ ] Ferramenta de migration integrada (`goose`, `migrate`)

---

## Licença

Este projeto é **software livre**, distribuído sob a licença [MIT](LICENSE).

Você pode usar, modificar e distribuir livremente, inclusive em projetos comerciais, desde que mantenha o aviso de copyright.

---

## Autores

Desenvolvido por [10LSoft](https://github.com/10LSoft).

Se o Boom te ajudou, considere dar uma ⭐ no repositório!
