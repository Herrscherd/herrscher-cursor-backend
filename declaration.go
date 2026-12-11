package cursor

import contracts "github.com/Herrscherd/herrscher-contracts"

const defaultContextWindow = 200_000

func backendDeclaration() *contracts.BackendDeclaration {
	return &contracts.BackendDeclaration{
		Login: contracts.LoginDeclaration{
			Command: []string{defaultCmd, "login"},
			Form:    contracts.LoginBrowser,
		},
		Status:    []string{defaultCmd, "status"},
		Workspace: workspacePreparer{},

		ContextWindow: defaultContextWindow,
		Owned: contracts.OwnedPaths{
			Worktree:    []string{mcpConfigRelative, agentsFileRelative},
			Overwritten: []string{agentsFileRelative},
		},
	}
}
