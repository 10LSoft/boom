package template

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"

	boomtemplates "boom/templates"
)

func Load(name string) (*template.Template, error) {
	content, err := fs.ReadFile(boomtemplates.FS, name)
	if err != nil {
		return nil, fmt.Errorf("ler template %s: %w", name, err)
	}

	tmpl, err := template.New(name).Funcs(FuncMap()).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("compilar template %s: %w", name, err)
	}

	return tmpl, nil
}

func Execute(w io.Writer, name string, data ViewModel) error {
	tmpl, err := Load(name)
	if err != nil {
		return err
	}

	if err := tmpl.Execute(w, data); err != nil {
		return fmt.Errorf("executar template %s: %w", name, err)
	}

	return nil
}
