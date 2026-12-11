package cursor

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"os/exec"
	"path"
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

type setupCatalog struct{}

func (setupCatalog) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	file, err := setupFiles.Open(path.Join("setup", name))
	if err != nil {
		return nil, fmt.Errorf("setup catalog: %w", err)
	}
	return file, nil
}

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
