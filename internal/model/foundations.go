package model

type Field struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}

type Foundations struct {
	Module   string  `yaml:"module"`
	Entity   string  `yaml:"entity"`
	Router   string  `yaml:"router"`
	Storage  string  `yaml:"storage"`
	IDField  string  `yaml:"id_field"`
	Fields   []Field `yaml:"fields"`
}
