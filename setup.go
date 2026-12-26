package cursor

import (
	"context"
	"embed"
	"os/exec"
	"strings"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	setupFieldKey  = "key"
	setupKeyPrefix = "cursor.setup."
	setupOrder     = 2
	cursorKeyEnv   = "CURSOR_API_KEY"
)

//go:embed setup
var setupFiles embed.FS

func setupDeclaration() *contracts.SetupDeclaration {
	return &contracts.SetupDeclaration{
		Module: "github.com/Herrscherd/herrscher-cursor-backend",
		About:  setupKeyPrefix + "about",
		Order:  setupOrder,
		Trial:  func(prompt string) []string { return []string{defaultCmd, "-p", prompt} },
		Screen: &contracts.SetupScreen{
			Modes: []contracts.SetupMode{{
				Fields: []contracts.SetupField{{Key: setupFieldKey, Env: cursorKeyEnv, Label: setupKeyPrefix + "key", Hint: setupKeyPrefix + "key_hint", Secret: true, Required: true}},
				Action: setupKeyPrefix + "probe",
				Check:  contracts.SetupCheck{Reads: []string{setupFieldKey}, Run: checkSetup},
			}},
		},
	}
}

func checkSetup(_ context.Context, probe contracts.SetupProbe) contracts.SetupResult {
	if _, err := exec.LookPath(defaultCmd); err != nil {
		return contracts.SetupResult{State: contracts.SetupCommandMissing, Name: defaultCmd}
	}
	if strings.TrimSpace(probe.Values[setupFieldKey]) == "" {
		return contracts.SetupResult{State: contracts.SetupKeyEmpty}
	}
	return contracts.SetupResult{State: contracts.SetupPassed, Message: contracts.SetupMessage{Key: setupKeyPrefix + "ok"}}
}
