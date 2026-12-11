package tests

import (
	"testing"

	"github.com/atozpw/go-billing-mobile-api/configs"
)

func TestConfigValidate(t *testing.T) {
	valid := &configs.Config{
		DBHost:     "localhost",
		DBPort:     "3306",
		DBDatabase: "billing",
		DBUsername: "root",
		SecretKey:  "secret",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}

	invalid := &configs.Config{DBHost: "localhost"}
	if err := invalid.Validate(); err == nil {
		t.Fatalf("expected validation error for missing required fields")
	}
}
