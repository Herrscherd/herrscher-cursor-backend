package cursor

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func registeredCursorPlugin(t *testing.T) contracts.Plugin {
	t.Helper()
	plugins := contracts.Default.Plugins()
	for index := range plugins {
		if plugins[index].Manifest.Kind == "cursor" {
			return plugins[index]
		}
	}
	t.Fatalf("the cursor plugin is not registered")
	return contracts.Plugin{}
}

func TestCursorManifestDeclaresItsMakerAndAccess(t *testing.T) {
	manifest := registeredCursorPlugin(t).Manifest
	if manifest.Maker != "Anysphere" || manifest.Access != contracts.AccessBoth {
		t.Fatalf("maker %q, access %q; want Anysphere, both", manifest.Maker, manifest.Access)
	}
}

func TestCursorManifestAndCatalogPassTheContractChecks(t *testing.T) {
	plugin := registeredCursorPlugin(t)
	if err := contracts.ValidateManifestFacts(plugin.Manifest); err != nil {
		t.Fatalf("manifest refused: %v", err)
	}
	specs := parseModelsOutput("composer-1 - Composer 1 (default)\n")
	if err := contracts.ValidateModelTexts(plugin.Catalog, specs); err != nil {
		t.Fatalf("model texts refused by the real catalog: %v", err)
	}
}

func TestCursorModelsCarryNoInventedText(t *testing.T) {
	specs := parseModelsOutput("composer-1 - Composer 1 (default)\ngpt-5 - GPT-5\n")
	if len(specs) == 0 {
		t.Fatalf("no model parsed, the fixture no longer exercises the discovery")
	}
	for index := range specs {
		spec := specs[index]
		if spec.Description != "" || spec.Role != "" {
			t.Fatalf("%s: description %q, role %q; want none", spec.ID, spec.Description, spec.Role)
		}
	}
}
