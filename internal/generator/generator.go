package generator

import (
	"fmt"
	"os"
	"path/filepath"

	"boom/internal/model"
	boomtemplate "boom/internal/template"
)

var outputFiles = map[string]string{
	"entity.go":     "entity.tmpl",
	"repository.go": "repository.tmpl",
	"handler.go":    "handler.tmpl",
	"main.go":       "main.tmpl",
}

type Generator struct{}

func New() *Generator {
	return &Generator{}
}

func (g *Generator) Generate(appDir string, config *model.Foundations) error {
	viewModel := boomtemplate.NewViewModel(config)

	for fileName, templateName := range outputFiles {
		targetPath := filepath.Join(appDir, fileName)

		outputFile, err := os.Create(targetPath)
		if err != nil {
			return fmt.Errorf("criar arquivo %s: %w", targetPath, err)
		}

		err = boomtemplate.Execute(outputFile, templateName, viewModel)
		closeErr := outputFile.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return fmt.Errorf("fechar arquivo %s: %w", targetPath, closeErr)
		}
	}

	return nil
}
