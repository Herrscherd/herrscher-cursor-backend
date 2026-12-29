package cursor

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func registeredCursorPlugin(t *testing.T) plugin.Plugin {
	t.Helper()
	plugins := plugin.Default.Plugins()
	for index := range plugins {
		if plugins[index].Manifest.Kind == "cursor" {
			return plugins[index]
		}
	}
	t.Fatalf("the cursor plugin is not registered")
	return plugin.Plugin{}
}

func TestCursorManifestDeclaresItsMakerAndAccess(t *testing.T) {
	manifest := registeredCursorPlugin(t).Manifest
	if manifest.Maker != "Anysphere" || manifest.Access != contracts.AccessBoth {
		t.Fatalf("maker %q, access %q; want Anysphere, both", manifest.Maker, manifest.Access)
	}
}

func TestCursorManifestAndCatalogPassTheContractChecks(t *testing.T) {
	declared := registeredCursorPlugin(t)
	if err := contracts.ValidateManifestFacts(declared.Manifest); err != nil {
		t.Fatalf("manifest refused: %v", err)
	}
	specs := parseModelsOutput("composer-1 - Composer 1 (default)\n")
	if err := plugin.ValidateModelTexts(declared.Catalog, specs); err != nil {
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
