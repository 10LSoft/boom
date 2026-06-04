package template

import (
	"html/template"
	"strings"

	"boom/internal/model"
)

func Capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

type ViewModel struct {
	Entity      string
	EntityLower string
	Fields      []model.Field
}

func NewViewModel(config *model.Foundations) ViewModel {
	return ViewModel{
		Entity:      config.Entity,
		EntityLower: strings.ToLower(config.Entity),
		Fields:      config.Fields,
	}
}

func FuncMap() template.FuncMap {
	return template.FuncMap{
		"capitalize": Capitalize,
	}
}
