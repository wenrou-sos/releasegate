package config

import "testing"

func TestDefaultConfigValid(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
}

func TestValidateRejectsUnknownStore(t *testing.T) {
	cfg := Default()
	cfg.Store = "bogus"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected unknown store to fail validation")
	}
}

func TestValidateRejectsEmptyDBPath(t *testing.T) {
	cfg := Default()
	cfg.DBPath = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected empty DB path to fail validation")
	}
}
