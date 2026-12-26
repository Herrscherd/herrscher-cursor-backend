package cursor

import (
	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const loginIssuer = "cursor.com"

func backendDeclaration() *contracts.BackendDeclaration {
	return &contracts.BackendDeclaration{
		Login: contracts.LoginDeclaration{
			Command: []string{defaultCmd, "login"},
			Form:    contracts.LoginBrowser,
			Issuer:  loginIssuer,
		},
		Status:    []string{defaultCmd, "status"},
		Workspace: workspacePreparer{},
		Owned: contracts.OwnedPaths{
			Worktree:    []string{mcpConfigRelative, workspace.AgentsFile},
			Overwritten: []string{workspace.AgentsFile},
		},
	}
}
