package model

type Field struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}

type Foundations struct {
	Entity string  `yaml:"entity"`
	Fields []Field `yaml:"fields"`
}
