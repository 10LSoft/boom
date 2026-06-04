package template

import (
	"fmt"
	"strings"
	"text/template"

	"boom/internal/model"
	"boom/internal/validator"
)

func Capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

type ViewModel struct {
	Module             string
	Entity             string
	EntityLower        string
	Router             string
	Storage            string
	IDField            string
	IDFieldCapitalized string
	IDFieldType        string
	Fields             []model.Field
	CreateFields       []model.Field
	UpdateFields       []model.Field
	IsChi              bool
	IsPostgres         bool
	HasDatabaseURL     bool
	HasTimeField       bool
	AutoIncrementID    bool
}

func NewViewModel(config *model.Foundations, appName string) (ViewModel, error) {
	validator.ApplyDefaults(config, appName)

	idField, idType, err := validator.ResolveIDField(config)
	if err != nil {
		return ViewModel{}, err
	}

	createFields := make([]model.Field, 0, len(config.Fields))
	updateFields := make([]model.Field, 0, len(config.Fields))
	hasTimeField := false
	for _, field := range config.Fields {
		if field.Type == "time.Time" {
			hasTimeField = true
		}
		if field.Name == idField && (idType == "int" || idType == "int64") {
			continue
		}
		createFields = append(createFields, field)
		if field.Name != idField {
			updateFields = append(updateFields, field)
		}
	}

	return ViewModel{
		Module:             config.Module,
		Entity:             config.Entity,
		EntityLower:        strings.ToLower(config.Entity),
		Router:             config.Router,
		Storage:            config.Storage,
		IDField:            idField,
		IDFieldCapitalized: Capitalize(idField),
		IDFieldType:        idType,
		Fields:             config.Fields,
		CreateFields:       createFields,
		UpdateFields:       updateFields,
		IsChi:              config.Router == "chi",
		IsPostgres:         config.Storage == "postgres",
		HasDatabaseURL:     config.Storage == "postgres",
		HasTimeField:       hasTimeField,
		AutoIncrementID:    idType == "int" || idType == "int64",
	}, nil
}

func FuncMap() template.FuncMap {
	return template.FuncMap{
		"capitalize": Capitalize,
		"lower":      strings.ToLower,
		"eq":         func(a, b string) bool { return a == b },
		"ne":         func(a, b string) bool { return a != b },
		"join":       strings.Join,
		"printf":     fmt.Sprintf,
		"add1":       func(i int) int { return i + 1 },
		"fieldCount": func(fields []model.Field) int { return len(fields) },
	}
}
