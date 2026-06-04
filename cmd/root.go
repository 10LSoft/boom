package cmd

import (
	"fmt"
	"strings"
)

func Execute(args []string) error {
	if len(args) < 2 {
		printUsage()
		return nil
	}

	command := args[0]
	appName := strings.ToLower(args[1])

	switch command {
	case "new":
		return HandleNew(appName)
	case "exec":
		return HandleExec(appName)
	default:
		return fmt.Errorf("comando '%s' não reconhecido", command)
	}
}

func printUsage() {
	fmt.Println("💥 BOOM - Framework de Geração de Código Rápido")
	fmt.Println("\nUso do sistema:")
	fmt.Println("  go run . new <nome_do_app>  - Cria a estrutura inicial com o foundations.yaml")
	fmt.Println("  go run . exec <nome_do_app> - Lê o foundations.yaml e gera o microsserviço completo")
}
