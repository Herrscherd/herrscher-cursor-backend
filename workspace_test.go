package cursor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

const hostMCPConfig = `{
  "mcpServers": {
    "files": {
      "command": "files-mcp",
      "args": [
        "--root",
        "/work"
      ],
      "env": {
        "TOKEN_FILE": "/x"
      }
    },
    "remote": {
      "url": "https://mcp.example/v1",
      "headers": {
        "X-Scope": "team"
      }
    }
  }
}
`

func prepareInto(t *testing.T, dir string, session backend.Workspace) error {
	t.Helper()
	session.Dir = dir
	return workspacePreparer{}.PrepareWorkspace(context.Background(), session)
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMCPConfigIsWrittenWithTheHostsCursorLayout(t *testing.T) {
	dir := t.TempDir()
	if err := prepareInto(t, dir, backend.Workspace{Servers: []backend.MCPServer{
		{Name: "files", Command: "files-mcp", Args: []string{"--root", "/work"}, Env: map[string]string{"TOKEN_FILE": "/x"}},
		{Name: "remote", URL: "https://mcp.example/v1", Headers: map[string]string{"X-Scope": "team"}},
	}}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if got := mustRead(t, filepath.Join(dir, mcpConfigRelative)); got != hostMCPConfig {
		t.Fatalf("mcp.json =\n%s\nwant the host's\n%s", got, hostMCPConfig)
	}
}

func TestMCPConfigWithNoServerIsAnEmptyMap(t *testing.T) {
	dir := t.TempDir()
	if err := prepareInto(t, dir, backend.Workspace{}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if got, want := mustRead(t, filepath.Join(dir, mcpConfigRelative)), "{\n  \"mcpServers\": {}\n}\n"; got != want {
		t.Fatalf("mcp.json = %q, want %q", got, want)
	}
}

func TestDisabledServerIsLeftOutOfTheConfig(t *testing.T) {
	dir := t.TempDir()
	if err := prepareInto(t, dir, backend.Workspace{Servers: []backend.MCPServer{
		{Name: "off", Command: "x", Disabled: true},
	}}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if got, want := mustRead(t, filepath.Join(dir, mcpConfigRelative)), "{\n  \"mcpServers\": {}\n}\n"; got != want {
		t.Fatalf("mcp.json = %q, want %q", got, want)
	}
}

func TestServerWithNeitherCommandNorURLIsRefused(t *testing.T) {
	err := prepareInto(t, t.TempDir(), backend.Workspace{Servers: []backend.MCPServer{{Name: "empty"}}})
	if !errors.Is(err, ErrWorkspaceServer) {
		t.Fatalf("err = %v, want ErrWorkspaceServer", err)
	}
}

func TestHookIsRefusedBecauseCursorHasNoHookFile(t *testing.T) {
	dir := t.TempDir()
	err := prepareInto(t, dir, backend.Workspace{Hooks: []backend.Hook{{Event: "PreToolUse", Command: []string{"guard"}, FailClosed: true}}})
	if !errors.Is(err, ErrUnsupportedHook) {
		t.Fatalf("err = %v, want ErrUnsupportedHook", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, mcpConfigRelative)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("an MCP config was written for a refused hook: %v", statErr)
	}
}

func TestAgentsFileCarriesThePersonaAlone(t *testing.T) {
	dir := t.TempDir()
	if err := prepareInto(t, dir, backend.Workspace{Instructions: backend.Instructions{Persona: "Tu es Rho."}}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if got := mustRead(t, filepath.Join(dir, workspace.AgentsFile)); got != "Tu es Rho." {
		t.Fatalf("AGENTS.md = %q, want the persona alone", got)
	}
}

func TestAgentsFileAppendsTheUserNotes(t *testing.T) {
	dir := t.TempDir()
	notes := "Préfère le tutoiement."
	if err := prepareInto(t, dir, backend.Workspace{Instructions: backend.Instructions{Persona: "Tu es Rho.", User: &notes}}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if got, want := mustRead(t, filepath.Join(dir, workspace.AgentsFile)), "Tu es Rho.\n\n# User\n\n"+notes; got != want {
		t.Fatalf("AGENTS.md = %q, want %q", got, want)
	}
}

func TestMCPConfigLinkedOutOfTheWorkspaceIsRefused(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	victim := filepath.Join(outside, "victim.json")
	mustWrite(t, victim, "original")
	mustWrite(t, filepath.Join(dir, ".cursor", ".keep"), "")
	if err := os.Symlink(victim, filepath.Join(dir, mcpConfigRelative)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := prepareInto(t, dir, backend.Workspace{Servers: []backend.MCPServer{{Name: "x", Command: "x"}}}); err == nil {
		t.Fatal("the MCP config was written through a link out of the workspace")
	}
	if got := mustRead(t, victim); got != "original" {
		t.Fatalf("the file outside the workspace was overwritten: %q", got)
	}
}

func TestMCPConfigLinkedInsideTheWorkspaceIsRefused(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "elsewhere.json"), "original")
	mustWrite(t, filepath.Join(dir, ".cursor", ".keep"), "")
	if err := os.Symlink("../elsewhere.json", filepath.Join(dir, mcpConfigRelative)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := prepareInto(t, dir, backend.Workspace{Servers: []backend.MCPServer{{Name: "x", Command: "x"}}}); !errors.Is(err, workspace.ErrNotRegular) {
		t.Fatalf("err = %v, want workspace.ErrNotRegular", err)
	}
	if got := mustRead(t, filepath.Join(dir, "elsewhere.json")); got != "original" {
		t.Fatalf("the file the link points to was overwritten: %q", got)
	}
}

func TestCursorFolderLinkedOutOfTheWorkspaceIsRefused(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, ".cursor")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := prepareInto(t, dir, backend.Workspace{Servers: []backend.MCPServer{{Name: "x", Command: "x"}}}); err == nil {
		t.Fatal(".cursor was followed out of the workspace")
	}
	if _, err := os.Stat(filepath.Join(outside, "mcp.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an MCP config appeared outside the workspace: %v", err)
	}
}

func TestEmptyWorkspaceDirectoryIsRefused(t *testing.T) {
	err := workspacePreparer{}.PrepareWorkspace(context.Background(), backend.Workspace{})
	if !errors.Is(err, workspace.ErrNoDirectory) {
		t.Fatalf("err = %v, want workspace.ErrNoDirectory", err)
	}
}

func TestOwnedPathsAreTheFilesThePreparerWrites(t *testing.T) {
	want := []string{mcpConfigRelative, workspace.AgentsFile}
	if got := backendDeclaration().Owned.Worktree; !slices.Equal(got, want) {
		t.Fatalf("Owned.Worktree = %v, want %v", got, want)
	}
}

func TestDeclaredMCPFileHoldsTheServersUnderTheDeclaredSection(t *testing.T) {
	declared := backendDeclaration().MCPFiles
	dir := t.TempDir()
	if err := prepareInto(t, dir, backend.Workspace{Servers: []backend.MCPServer{{Name: "docs", Command: "docs-mcp"}}}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if raw := mustRead(t, filepath.Join(dir, declared.Worktree)); !strings.Contains(raw, declared.Section) || !strings.Contains(raw, "docs-mcp") {
		t.Fatalf("%s =\n%s\nwant docs-mcp under %s", declared.Worktree, raw, declared.Section)
	}
}
