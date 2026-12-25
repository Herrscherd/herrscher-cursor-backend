package cursor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/assets"
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/i18n/i18ntest"
)

func TestTheRegisteredSetupIsValid(t *testing.T) {
	plugins := contracts.Default.Plugins()
	found := false
	for index := range plugins {
		if plugins[index].Manifest.Kind != "cursor" {
			continue
		}
		found = plugins[index].Setup != nil
		if err := contracts.ValidateSetup(&plugins[index]); err != nil {
			t.Fatalf("ValidateSetup = %v, want nil", err)
		}
	}
	if !found {
		t.Fatal("the plugin registers no setup")
	}
	i18ntest.Check(t, assets.Folder{Files: setupFiles, Name: "setup"})
}

func TestSetupNeedsTheCLIAndAKey(t *testing.T) {
	probe := func(key string) contracts.SetupProbe {
		return contracts.SetupProbe{Values: map[string]string{setupFieldKey: key}}
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if got := checkSetup(t.Context(), probe("key")); got.State != contracts.SetupCommandMissing || got.Name != defaultCmd {
		t.Fatalf("check = %+v, want the CLI missing", got)
	}
	if err := os.WriteFile(filepath.Join(dir, defaultCmd), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := checkSetup(t.Context(), probe("")); got.State != contracts.SetupKeyEmpty {
		t.Fatalf("check = %+v, want an empty key", got)
	}
	if got := checkSetup(t.Context(), probe("key")); got.State != contracts.SetupPassed {
		t.Fatalf("check = %+v, want passed", got)
	}
}

func TestSetupTrialAsksThePromptOnce(t *testing.T) {
	if got := strings.Join(setupDeclaration().Trial("hi"), " "); got != "agent -p hi" {
		t.Fatalf("trial = %q", got)
	}
}
