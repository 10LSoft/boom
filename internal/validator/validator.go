package validator

import (
	"fmt"
	"strings"

	"boom/internal/model"
)

var allowedFieldTypes = map[string]struct{}{
	"int":        {},
	"int64":      {},
	"string":     {},
	"bool":       {},
	"float64":    {},
	"time.Time":  {},
}

var allowedRouters = map[string]struct{}{
	"std": {},
	"chi": {},
}

var allowedStorage = map[string]struct{}{
	"memory":   {},
	"postgres": {},
}

func Validate(config *model.Foundations) error {
	if strings.TrimSpace(config.Entity) == "" {
		return fmt.Errorf("entity is required")
	}

	if len(config.Fields) == 0 {
		return fmt.Errorf("at least one field is required")
	}

	fieldNames := make(map[string]struct{}, len(config.Fields))
	for _, field := range config.Fields {
		if strings.TrimSpace(field.Name) == "" {
			return fmt.Errorf("field name cannot be empty")
		}

		if _, ok := fieldNames[field.Name]; ok {
			return fmt.Errorf("duplicate field name %q", field.Name)
		}
		fieldNames[field.Name] = struct{}{}

		if strings.TrimSpace(field.Type) == "" {
			return fmt.Errorf("field %q: type is required", field.Name)
		}

		if _, ok := allowedFieldTypes[field.Type]; !ok {
			return fmt.Errorf("field %q: unsupported type %q (allowed: int, int64, string, bool, float64, time.Time)", field.Name, field.Type)
		}
	}

	router := NormalizeRouter(config.Router)
	if _, ok := allowedRouters[router]; !ok {
		return fmt.Errorf("router %q is invalid (allowed: std, chi)", config.Router)
	}

	storage := NormalizeStorage(config.Storage)
	if _, ok := allowedStorage[storage]; !ok {
		return fmt.Errorf("storage %q is invalid (allowed: memory, postgres)", config.Storage)
	}

	if _, _, err := ResolveIDField(config); err != nil {
		return err
	}

	if config.IDField != "" {
		if _, ok := fieldNames[config.IDField]; !ok {
			return fmt.Errorf("id_field %q not found in fields", config.IDField)
		}
	}

	return nil
}

func NormalizeRouter(router string) string {
	if strings.TrimSpace(router) == "" {
		return "std"
	}
	return strings.ToLower(strings.TrimSpace(router))
}

func NormalizeStorage(storage string) string {
	if strings.TrimSpace(storage) == "" {
		return "memory"
	}
	return strings.ToLower(strings.TrimSpace(storage))
}

func ResolveIDField(config *model.Foundations) (name string, typ string, err error) {
	if config.IDField != "" {
		for _, field := range config.Fields {
			if field.Name == config.IDField {
				return field.Name, field.Type, nil
			}
		}
		return "", "", fmt.Errorf("id_field %q not found in fields", config.IDField)
	}

	for _, field := range config.Fields {
		if field.Name == "id" {
			return field.Name, field.Type, nil
		}
	}

	for _, field := range config.Fields {
		switch field.Type {
		case "int", "int64", "string":
			return field.Name, field.Type, nil
		}
	}

	return "", "", fmt.Errorf("no suitable id field found; define id_field or add a field named id")
}

func ApplyDefaults(config *model.Foundations, appName string) {
	config.Router = NormalizeRouter(config.Router)
	config.Storage = NormalizeStorage(config.Storage)

	if strings.TrimSpace(config.Module) == "" {
		config.Module = fmt.Sprintf("github.com/example/%s", appName)
	}
}
