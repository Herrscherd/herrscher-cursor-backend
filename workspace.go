package cursor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const mcpConfigRelative = ".cursor/mcp.json"

var (
	// ErrWorkspaceServer reports an MCP server that declares neither a command nor a URL.
	ErrWorkspaceServer = errors.New("mcp server declares neither a command nor a URL")
	// ErrUnsupportedHook reports a hook that cursor has no hook file for, which is refused rather than dropped.
	ErrUnsupportedHook = errors.New("cursor has no hook file for this hook")
)

type workspacePreparer struct{}

func (workspacePreparer) PrepareWorkspace(_ context.Context, session contracts.Workspace) error {
	if len(session.Hooks) > 0 {
		return fmt.Errorf("%w: %s", ErrUnsupportedHook, session.Hooks[0].Event)
	}
	return workspace.Prepare(session.Dir, func(root *os.Root) error {
		if err := writeMCPConfig(root, session.Servers); err != nil {
			return fmt.Errorf("mcp config: %w", err)
		}
		if err := workspace.WriteAgents(root, session.Instructions.Persona, session.Instructions.User); err != nil {
			return fmt.Errorf("agents: %w", err)
		}
		return nil
	})
}

type mcpDocument struct {
	MCPServers map[string]mcpEntry `json:"mcpServers"`
}

type mcpEntry struct {
	URL     string            `json:"url,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

func writeMCPConfig(root *os.Root, servers []contracts.MCPServer) error {
	document := mcpDocument{MCPServers: make(map[string]mcpEntry, len(servers))}
	for idx := range servers {
		server := &servers[idx]
		if server.Disabled {
			continue
		}
		entry, err := mcpEntryOf(server)
		if err != nil {
			return err
		}
		document.MCPServers[server.Name] = entry
	}
	content, err := encodeJSON(document)
	if err != nil {
		return err
	}
	return workspace.WriteFile(root, mcpConfigRelative, content)
}

func mcpEntryOf(server *contracts.MCPServer) (mcpEntry, error) {
	switch {
	case server.Command != "":
		return mcpEntry{Command: server.Command, Args: server.Args, Env: server.Env}, nil
	case server.URL != "":
		return mcpEntry{URL: server.URL, Env: server.Env, Headers: server.Headers}, nil
	default:
		return mcpEntry{}, fmt.Errorf("%w: %s", ErrWorkspaceServer, server.Name)
	}
}

func encodeJSON(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
