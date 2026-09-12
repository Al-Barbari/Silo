package integration_test

import (
	"testing"

	"github.com/Al-Barbari/silo/internal/cli"
)

func TestCLIVersion(t *testing.T) {
	if cli.Version == "" {
		t.Fatal("Expected CLI Version to be defined, got empty string")
	}
	if cli.AppName != "silo" {
		t.Fatalf("Expected AppName to be 'silo', got %q", cli.AppName)
	}
}
