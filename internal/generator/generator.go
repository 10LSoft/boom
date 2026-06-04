package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"boom/internal/model"
	boomtemplate "boom/internal/template"
	"boom/internal/validator"
)

type Generator struct{}

func New() *Generator {
	return &Generator{}
}

func (g *Generator) Generate(appDir string, config *model.Foundations) error {
	validator.ApplyDefaults(config, filepath.Base(appDir))

	viewModel, err := boomtemplate.NewViewModel(config, filepath.Base(appDir))
	if err != nil {
		return err
	}

	router := config.Router
	entityFile := strings.ToLower(config.Entity) + "_handler.go"
	entityTestFile := strings.ToLower(config.Entity) + "_handler_test.go"
	serviceFile := strings.ToLower(config.Entity) + "_service.go"
	serviceTestFile := strings.ToLower(config.Entity) + "_service_test.go"

	files := map[string]string{
		"go.mod":                                      "common/go_mod.tmpl",
		"Makefile":                                    "common/makefile.tmpl",
		"Dockerfile":                                  "common/dockerfile.tmpl",
		".dockerignore":                               "common/dockerignore.tmpl",
		"internal/config/config.go":                   "common/config.tmpl",
		"internal/domain/entity.go":                 "common/domain_entity.tmpl",
		"internal/domain/errors.go":                   "common/domain_errors.tmpl",
		"internal/handler/response.go":                "common/response.tmpl",
		"internal/handler/health.go":                  "common/health.tmpl",
		"internal/service/" + serviceFile:             "common/service.tmpl",
		"internal/service/" + serviceTestFile:         "common/service_test.tmpl",
		"cmd/server/main.go":                          router + "/main.tmpl",
		"internal/handler/" + entityFile:              router + "/handler.tmpl",
		"internal/handler/" + entityTestFile:          router + "/handler_test.tmpl",
	}

	if config.Storage == "postgres" {
		files["internal/repository/postgres.go"] = "postgres/repository.tmpl"
		files["migrations/001_init.sql"] = "postgres/migration.tmpl"
	} else {
		files["internal/repository/memory.go"] = "memory/repository.tmpl"
	}

	for targetPath, templatePath := range files {
		fullPath := filepath.Join(appDir, targetPath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return fmt.Errorf("create directory for %s: %w", fullPath, err)
		}

		outputFile, err := os.Create(fullPath)
		if err != nil {
			return fmt.Errorf("create file %s: %w", fullPath, err)
		}

		err = boomtemplate.Execute(outputFile, templatePath, viewModel)
		closeErr := outputFile.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return fmt.Errorf("close file %s: %w", fullPath, closeErr)
		}
	}

	return nil
}
