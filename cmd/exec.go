package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"boom/internal/generator"
	"boom/internal/parser"
)

func HandleExec(appName string) error {
	if appName == "" {
		return fmt.Errorf("you must specify the app name (example: go run . exec users)")
	}

	yamlPath := filepath.Join(appName, "foundations.yaml")
	if _, err := os.Stat(yamlPath); os.IsNotExist(err) {
		return fmt.Errorf("file %s not found; run 'new' first", yamlPath)
	}

	config, err := parser.LoadFoundations(yamlPath)
	if err != nil {
		return fmt.Errorf("process foundations.yaml: %w", err)
	}

	if err := generator.New().Generate(appName, config); err != nil {
		return err
	}

	fmt.Printf("\nBOOM! Microservice for '%s' generated successfully!\n", config.Entity)
	fmt.Printf("Files created in ./%s/:\n", appName)
	fmt.Println("  ├── cmd/server/main.go")
	fmt.Println("  ├── internal/config/config.go")
	fmt.Println("  ├── internal/domain/")
	fmt.Println("  ├── internal/repository/")
	fmt.Println("  ├── internal/service/")
	fmt.Println("  ├── internal/handler/")
	fmt.Println("  ├── go.mod")
	fmt.Println("  ├── Makefile")
	fmt.Println("  └── Dockerfile")
	if config.Storage == "postgres" {
		fmt.Println("  └── migrations/001_init.sql")
	}
	fmt.Printf("\nRun the service:\n  cd %s && go mod tidy && go run ./cmd/server\n", appName)
	return nil
}
