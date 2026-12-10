package cursor

import contracts "github.com/Herrscherd/herrscher-contracts"

func backendDeclaration() *contracts.BackendDeclaration {
	return &contracts.BackendDeclaration{
		Login: contracts.LoginDeclaration{
			Command: []string{defaultCmd, "login"},
			Form:    contracts.LoginBrowser,
		},
		Status:    []string{defaultCmd, "status"},
		Workspace: workspacePreparer{},
		Owned: contracts.OwnedPaths{
			Worktree:    []string{mcpConfigRelative, agentsFileRelative},
			Overwritten: []string{agentsFileRelative},
		},
	}
}
