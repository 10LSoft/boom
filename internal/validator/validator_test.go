package validator_test

import (
	"testing"

	"boom/internal/model"
	"boom/internal/validator"
)

func TestValidateSuccess(t *testing.T) {
	config := &model.Foundations{
		Entity:  "User",
		Router:  "std",
		Storage: "memory",
		Fields: []model.Field{
			{Name: "id", Type: "int"},
			{Name: "name", Type: "string"},
		},
	}

	if err := validator.Validate(config); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
}

func TestValidateMissingEntity(t *testing.T) {
	config := &model.Foundations{
		Fields: []model.Field{{Name: "id", Type: "int"}},
	}

	if err := validator.Validate(config); err == nil {
		t.Fatal("expected validation error for missing entity")
	}
}

func TestValidateInvalidRouter(t *testing.T) {
	config := &model.Foundations{
		Entity: "User",
		Router: "gin",
		Fields: []model.Field{{Name: "id", Type: "int"}},
	}

	if err := validator.Validate(config); err == nil {
		t.Fatal("expected validation error for invalid router")
	}
}

func TestValidateInvalidFieldType(t *testing.T) {
	config := &model.Foundations{
		Entity: "User",
		Fields: []model.Field{{Name: "id", Type: "uuid"}},
	}

	if err := validator.Validate(config); err == nil {
		t.Fatal("expected validation error for invalid field type")
	}
}

func TestResolveIDFieldExplicit(t *testing.T) {
	config := &model.Foundations{
		Entity:  "User",
		IDField: "email",
		Fields: []model.Field{
			{Name: "email", Type: "string"},
			{Name: "name", Type: "string"},
		},
	}

	name, typ, err := validator.ResolveIDField(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if name != "email" || typ != "string" {
		t.Fatalf("unexpected id field: %s %s", name, typ)
	}
}
