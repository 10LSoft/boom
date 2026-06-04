# Contributing to Boom

Thank you for your interest in contributing to **Boom**! This project is free and open-source software, and community contributions help it grow.

> **Languages:** This guide is written in English for international contributors. Documentation is also available in [Portuguese (README.md)](README.md) and [English (README.en.md)](README.en.md).

---

## Code of Conduct

Be respectful and constructive. We welcome contributors of all experience levels. Harassment, discrimination, and hostile behavior are not tolerated.

---

## How Can I Contribute?

### Reporting Bugs

Open an [issue](https://github.com/10LSoft/boom/issues) with:

- A clear, descriptive title
- Steps to reproduce the problem
- Expected vs. actual behavior
- Go version (`go version`) and operating system
- Relevant logs or error messages

### Suggesting Features

Open an issue describing:

- The problem you want to solve
- Your proposed solution
- Alternatives you considered
- How it fits the project's scope (YAML-driven microservice generation)

### Submitting Pull Requests

1. **Fork** the repository
2. **Create a branch** from `main`:
   ```bash
   git checkout -b feat/short-description
   ```
3. **Make your changes** — keep the scope focused
4. **Verify the build**:
   ```bash
   go build ./...
   go run . new testapp
   go run . exec testapp
   cd testapp && go build .
   ```
5. **Commit** with a clear message:
   ```bash
   git commit -m "feat: add YAML validation for empty entity"
   ```
6. **Push** and open a Pull Request against `main`

---

## Development Guidelines

### Project Structure

```
boom/
├── cmd/           # CLI commands (new, exec)
├── internal/      # Private packages (model, parser, generator, etc.)
└── templates/     # Code generation templates (.tmpl)
```

Keep business logic in `internal/` packages. The `main.go` file should remain a thin entrypoint.

### Code Style

- Follow existing conventions in the codebase
- Match naming, import grouping, and error-handling patterns already in use
- Prefer simple, concrete functions over premature abstractions
- Add comments only for non-obvious business logic
- Keep changes minimal and focused on the task at hand

### Templates

If you modify files in `templates/`:

- Ensure generated code compiles (`go run . exec <app> && cd <app> && go build .`)
- Avoid breaking changes to the default `foundations.yaml` schema without discussion
- Document new template variables or output files in the README

### Commits

Use concise, descriptive commit messages. Prefixes are encouraged:

| Prefix    | Use case                          |
|-----------|-----------------------------------|
| `feat:`   | New feature                       |
| `fix:`    | Bug fix                           |
| `docs:`   | Documentation only                |
| `refactor:` | Code change without behavior change |
| `test:`   | Adding or updating tests          |
| `chore:`  | Maintenance (deps, tooling)       |

---

## Testing

Automated tests are still being expanded. Until then, manually verify:

```bash
# Build the CLI
go build ./...

# Scaffold and generate a sample app
go run . new myapp
go run . exec myapp

# Ensure generated code compiles
cd myapp && go build .
```

When adding tests, prefer golden-file tests for the generator output in `internal/generator/`.

---

## Documentation

- Update **both** [README.md](README.md) and [README.en.md](README.en.md) when changing user-facing behavior
- Keep examples runnable and consistent between language versions

---

## License

By contributing to Boom, you agree that your contributions will be licensed under the [MIT License](LICENSE).

---

## Questions?

Open an issue or start a discussion on GitHub. We're happy to help you get started!
