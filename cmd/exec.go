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
		return fmt.Errorf("você precisa especificar o nome do app (exemplo: go run . exec users)")
	}

	yamlPath := filepath.Join(appName, "foundations.yaml")
	if _, err := os.Stat(yamlPath); os.IsNotExist(err) {
		return fmt.Errorf("o arquivo %s não foi encontrado; rode 'new' primeiro", yamlPath)
	}

	config, err := parser.LoadFoundations(yamlPath)
	if err != nil {
		return fmt.Errorf("processar foundations.yaml: %w", err)
	}

	if err := generator.New().Generate(appName, config); err != nil {
		return err
	}

	fmt.Printf("\n🔥 BOOM! O seu microsserviço para '%s' foi gerado por completo!\n", config.Entity)
	fmt.Printf("📂 Arquivos criados na pasta ./%s/:\n", appName)
	fmt.Println("  ├── entity.go     (Estrutura de dados tipada)")
	fmt.Println("  ├── repository.go (Camada de persistência em memória)")
	fmt.Println("  ├── handler.go    (Lógica de endpoints REST)")
	fmt.Println("  └── main.go       (Motor do servidor HTTP)")
	fmt.Printf("\n🏃‍♂️ Para rodar a aplicação criada, execute:\n  cd %s && go run .\n", appName)
	return nil
}
