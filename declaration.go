package cursor

import (
	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

const loginIssuer = "cursor.com"

func backendDeclaration() *backend.Declaration {
	return &backend.Declaration{
		Login: backend.LoginDeclaration{
			Command: []string{defaultCmd, "login"},
			Form:    backend.LoginBrowser,
			Issuer:  loginIssuer,
		},
		Status:    []string{defaultCmd, "status"},
		Workspace: workspacePreparer{},
		Owned: backend.OwnedPaths{
			Worktree:    []string{mcpConfigRelative, workspace.AgentsFile},
			Overwritten: []string{workspace.AgentsFile},
		},
		MCPFiles: backend.MCPFilesDeclaration{
			User:     mcpConfigRelative,
			Worktree: mcpConfigRelative,
			Section:  "mcpServers",
		},
	}
}
