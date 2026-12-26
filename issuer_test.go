package cursor

import "testing"

func TestDeclarationNamesTheCursorLoginIssuer(t *testing.T) {
	if got := backendDeclaration().Login.Issuer; got != "cursor.com" {
		t.Fatalf("Login.Issuer = %q, want cursor.com", got)
	}
}
