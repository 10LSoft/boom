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
		return fmt.Errorf("create directory: %w", err)
	}

	entityName := boomtemplate.Capitalize(strings.ToLower(appName))
	modulePath := fmt.Sprintf("github.com/example/%s", appName)

	yamlContent := fmt.Sprintf(`# Central configuration file for app: %s
module: %s
entity: %s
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
`, appName, modulePath, entityName)

	filePath := filepath.Join(appName, "foundations.yaml")
	if err := os.WriteFile(filePath, []byte(yamlContent), 0o644); err != nil {
		return fmt.Errorf("create foundations.yaml: %w", err)
	}

	return nil
}
