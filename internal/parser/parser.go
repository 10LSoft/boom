package parser

import (
	"os"

	"boom/internal/model"
	"boom/internal/validator"

	"gopkg.in/yaml.v3"
)

func LoadFoundations(filePath string) (*model.Foundations, error) {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var config model.Foundations
	if err := yaml.Unmarshal(file, &config); err != nil {
		return nil, err
	}

	if err := validator.Validate(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
