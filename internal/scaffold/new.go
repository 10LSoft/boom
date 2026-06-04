package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	boomtemplate "boom/internal/template"
)

func CreateApp(appName string) error {
	if err := os.MkdirAll(appName, os.ModePerm); err != nil {
		return fmt.Errorf("criar diretório: %w", err)
	}

	entityName := boomtemplate.Capitalize(strings.ToLower(appName))
	yamlContent := fmt.Sprintf(`# Arquivo de configuração central do app: %s
entity: %s
fields:
  - name: id
    type: int
  - name: name
    type: string
  - name: email
    type: string
`, appName, entityName)

	filePath := filepath.Join(appName, "foundations.yaml")
	if err := os.WriteFile(filePath, []byte(yamlContent), 0o644); err != nil {
		return fmt.Errorf("criar foundations.yaml: %w", err)
	}

	return nil
}
