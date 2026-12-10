package cursor

import (
	"slices"
	"testing"
)

func TestBackendDeclarationIsValid(t *testing.T) {
	if err := backendDeclaration().Validate(); err != nil {
		t.Fatalf("declaration does not validate: %v", err)
	}
}

func TestBackendDeclarationUsesTheCurrentAgentSubcommands(t *testing.T) {
	declaration := backendDeclaration()
	if !slices.Equal(declaration.Login.Command, []string{"agent", "login"}) {
		t.Fatalf("login = %v, want agent login", declaration.Login.Command)
	}
	if !slices.Equal(declaration.Status, []string{"agent", "status"}) {
		t.Fatalf("status = %v, want agent status", declaration.Status)
	}
}
