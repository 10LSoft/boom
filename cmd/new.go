package cmd

import (
	"fmt"

	"boom/internal/scaffold"
)

func HandleNew(appName string) error {
	if appName == "" {
		return fmt.Errorf("você precisa especificar o nome do app (exemplo: go run . new users)")
	}

	if err := scaffold.CreateApp(appName); err != nil {
		return err
	}

	fmt.Printf("🚀 App '%s' inicializado com sucesso!\n", appName)
	fmt.Printf("👉 Próximo passo: Altere ./%s/foundations.yaml e depois rode 'go run . exec %s'\n", appName, appName)
	return nil
}
