package cursor

import (
	"context"
	"embed"
	"os/exec"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const (
	setupFieldKey  = "key"
	setupKeyPrefix = "cursor.setup."
	setupOrder     = 2
	cursorKeyEnv   = "CURSOR_API_KEY"
)

//go:embed setup
var setupFiles embed.FS

func setupDeclaration() *plugin.SetupDeclaration {
	return &plugin.SetupDeclaration{
		Module: "github.com/Herrscherd/herrscher-cursor-backend",
		About:  setupKeyPrefix + "about",
		Order:  setupOrder,
		Trial:  func(prompt string) []string { return []string{defaultCmd, "-p", prompt} },
		Screen: &plugin.SetupScreen{
			Modes: []plugin.SetupMode{{
				Fields: []plugin.SetupField{{Key: setupFieldKey, Env: cursorKeyEnv, Label: setupKeyPrefix + "key", Hint: setupKeyPrefix + "key_hint", Secret: true, Required: true}},
				Action: setupKeyPrefix + "probe",
				Check:  plugin.SetupCheck{Reads: []string{setupFieldKey}, Run: checkSetup},
			}},
		},
	}
}

func checkSetup(_ context.Context, probe plugin.SetupProbe) plugin.SetupResult {
	if _, err := exec.LookPath(defaultCmd); err != nil {
		return plugin.SetupResult{State: plugin.SetupCommandMissing, Name: defaultCmd}
	}
	if strings.TrimSpace(probe.Values[setupFieldKey]) == "" {
		return plugin.SetupResult{State: plugin.SetupKeyEmpty}
	}
	return plugin.SetupResult{State: plugin.SetupPassed, Message: plugin.SetupMessage{Key: setupKeyPrefix + "ok"}}
}
