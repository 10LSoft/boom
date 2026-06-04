# 💥 Boom

**Gerador de microsserviços HTTP em Go a partir de um arquivo YAML.**

O Boom transforma uma definição simples de entidade (`foundations.yaml`) em um microsserviço funcional — com struct tipada, repositório em memória, handlers REST e servidor HTTP prontos para rodar.

> Software livre. Contribuições são bem-vindas.

**Outros idiomas:** [English (README.en.md)](README.en.md)

**Documentação:** [Roadmap Junho 2026 — alterações implementadas](docs/roadmap-june-2026.md)

---

## Por que usar o Boom?

Criar a estrutura inicial de um microsserviço envolve código repetitivo: struct, rotas, handlers, wiring do servidor. O Boom automatiza esse boilerplate para que você foque na lógica de negócio.

**Em dois comandos você tem um serviço HTTP funcional:**

```bash
go run . new users
go run . exec users
cd users && go run .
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
# Arquivo de configuração central do app: users
entity: Users
fields:
  - name: id
    type: int
  - name: name
    type: string
  - name: email
    type: string
```

### 2. Personalizar a entidade

Edite `users/foundations.yaml` — defina o nome da entidade e os campos que o microsserviço deve expor.

### 3. Gerar o microsserviço

```bash
go run . exec users
```

Arquivos gerados em `users/`:

| Arquivo         | Descrição                                      |
|-----------------|------------------------------------------------|
| `entity.go`     | Struct da entidade com tags JSON               |
| `repository.go` | Persistência em memória (`Create`, `GetAll`)   |
| `handler.go`    | Endpoints REST (GET e POST)                    |
| `main.go`       | Servidor HTTP na porta `:8080`                 |

### 4. Executar

```bash
cd users && go run .
```

Teste os endpoints:

```bash
# Listar registros (inicialmente vazio)
curl http://localhost:8080/users

# Criar um registro
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "name": "Ana", "email": "ana@example.com"}'
```

---

## Comandos

| Comando | Descrição |
|---------|-----------|
| `go run . new <app>`  | Cria a pasta do app com `foundations.yaml` |
| `go run . exec <app>` | Gera o microsserviço a partir do YAML      |

---

## Formato do `foundations.yaml`

```yaml
entity: Product          # Nome da entidade (PascalCase recomendado)
fields:
  - name: id             # Nome do campo (snake_case)
    type: int            # Tipo Go: int, string, float64, bool, etc.
  - name: name
    type: string
  - name: price
    type: float64
```

O campo `entity` define o nome da struct gerada e das funções associadas (`ProductHandler`, `ProductRepository`, etc.). A rota HTTP usa o nome em minúsculas (`/product`).

---

## Arquitetura do projeto

```
boom/
├── main.go                 # Entrypoint
├── cmd/                    # Comandos CLI (new, exec)
├── internal/
│   ├── model/              # Tipos compartilhados (Field, Foundations)
│   ├── parser/             # Leitura do foundations.yaml
│   ├── scaffold/           # Criação inicial do app
│   ├── generator/          # Orquestração da geração de código
│   └── template/           # Helpers e execução de templates
└── templates/              # Templates Go embarcados (.tmpl)
    ├── entity.tmpl
    ├── repository.tmpl
    ├── handler.tmpl
    └── main.tmpl
```

Os templates ficam em arquivos `.tmpl` separados — você pode customizá-los para adaptar o código gerado ao seu padrão de projeto.

---

## Personalizando os templates

Os templates em `templates/` controlam o código gerado. Para alterar o comportamento padrão dos microsserviços (por exemplo, adicionar middleware, trocar a porta ou incluir validação), edite os arquivos `.tmpl` e recompile o Boom:

```bash
go build .
go run . exec users   # regenera com os templates atualizados
```

> **Nota:** arquivos gerados dentro da pasta do app (`users/`, etc.) serão sobrescritos ao rodar `exec` novamente. Mantenha customizações nos templates do Boom ou em camadas separadas do código gerado.

---

## Contribuindo

Contribuições são bem-vindas — issues, sugestões e pull requests.

Consulte o guia completo em [CONTRIBUTING.md](CONTRIBUTING.md).

---

## Roadmap

Itens concluídos em junho/2026 estão documentados em [docs/roadmap-june-2026.md](docs/roadmap-june-2026.md), incluindo layout idiomático, CRUD REST, router `std`/`chi`, validação YAML, testes gerados, Docker/Makefile e PostgreSQL.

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
