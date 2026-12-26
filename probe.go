package cursor

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"time"

	"github.com/Herrscherd/herrscher-backend-kit/child"
	"github.com/Herrscherd/herrscher-backend-kit/health"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	loginStatusAuthenticated   = "authenticated"
	loginStatusPartial         = "partially-authenticated"
	loginStatusUnauthenticated = "unauthenticated"
	deepProbePrompt            = "Reply with the single word OK."
	rateLimitText              = "rate limit"
	reasonOutputTooLarge       = "output too large"
	reasonUnreadableStatus     = "unreadable status"
	reasonAccountCheckFailed   = "account check failed"
	reasonTurnFailed           = "turn failed"
	reasonDirMissing           = "working directory missing"
	reasonProfileUnsupported   = "profiles not supported"
)

type loginStatus struct {
	Status   string `json:"status"`
	UserInfo *struct {
		Email string `json:"email"`
	} `json:"userInfo"`
}

func probe(ctx context.Context, access contracts.ProbeAccess) contracts.ProbeReport {
	if access.Account != "" {
		return health.Unreachable(contracts.HealthOff, reasonProfileUnsupported)
	}
	base := probeCommand(access)
	started := time.Now()
	report, isSignedIn := statusReport(ctx, base)
	if access.Deep && isSignedIn {
		report = deepReport(ctx, base, access.Config, report)
	}
	report.Latency = time.Since(started)
	report.Version = cliVersion(ctx, base)
	return report
}

func cliVersion(ctx context.Context, base []string) string {
	output, err := child.Command{Argv: append(slices.Clone(base), "--version")}.Capture(ctx, "", child.CaptureLimit)
	if err != nil {
		return ""
	}
	return health.Version(output.Stdout)
}

func probeCommand(access contracts.ProbeAccess) []string {
	if configured := access.Config.Get("cmd"); configured != "" {
		return child.SplitCommand(configured, defaultCmd)
	}
	if access.Getenv == nil {
		return []string{defaultCmd}
	}
	return child.SplitCommand(access.Getenv("CURSOR_CMD"), defaultCmd)
}

func statusReport(ctx context.Context, base []string) (contracts.ProbeReport, bool) {
	output, err := child.Command{Argv: append(slices.Clone(base), "status", "--format", "json")}.Capture(ctx, "", child.CaptureLimit)
	if err != nil {
		return health.CommandFailure(ctx, err), false
	}
	if output.IsStdoutCut {
		return health.Unreachable(contracts.HealthDown, reasonOutputTooLarge), false
	}
	var status loginStatus
	if json.Unmarshal([]byte(output.Stdout), &status) != nil {
		return health.Unreachable(contracts.HealthDown, reasonUnreadableStatus), false
	}
	return loginReport(status, base)
}

func loginReport(status loginStatus, base []string) (contracts.ProbeReport, bool) {
	switch status.Status {
	case loginStatusAuthenticated:
		return signedInReport(status, base), true
	case loginStatusPartial, loginStatusUnauthenticated:
		return contracts.ProbeReport{
			State:  contracts.HealthOff,
			Detail: contracts.Notice{Code: contracts.CodeHealthNotLoggedIn},
			Remedy: loginRemedy(base),
		}, false
	}
	return health.Unreachable(contracts.HealthDown, reasonUnreadableStatus), false
}

func signedInReport(status loginStatus, base []string) contracts.ProbeReport {
	switch {
	case status.UserInfo == nil:
		report := health.Unreachable(contracts.HealthDegraded, reasonAccountCheckFailed)
		report.Remedy = loginRemedy(base)
		return report
	case status.UserInfo.Email != "":
		return contracts.ProbeReport{
			State:  contracts.HealthOK,
			Detail: contracts.Notice{Code: contracts.CodeHealthSignedInAs, Args: []contracts.Arg{contracts.Text("Name", status.UserInfo.Email)}},
		}
	}
	return health.Connected()
}

func deepReport(ctx context.Context, base []string, config contracts.PluginConfig, signedIn contracts.ProbeReport) contracts.ProbeReport {
	if failed, isFailed := deepFailure(ctx, base, config); isFailed {
		return failed
	}
	if signedIn.State != contracts.HealthOK {
		return health.Connected()
	}
	return signedIn
}

func deepFailure(ctx context.Context, base []string, config contracts.PluginConfig) (contracts.ProbeReport, bool) {
	dir := config.Get("dir")
	if dir != "" {
		if _, err := os.Stat(dir); err != nil {
			return health.Unreachable(contracts.HealthDown, reasonDirMissing), true
		}
	}
	argv := append(baseArgv(base, "json", config.Get("model"), ""), "--mode", "ask", deepProbePrompt)
	output, err := child.Command{Argv: argv, Dir: dir}.Capture(ctx, "", child.CaptureLimit)
	if err == nil && isAnsweredTurn(output) {
		return contracts.ProbeReport{}, false
	}
	switch {
	case output.Mentions(authRequiredText):
		return contracts.ProbeReport{
			State:  contracts.HealthDown,
			Detail: contracts.Notice{Code: contracts.CodeHealthCredentialsRefused},
			Remedy: loginRemedy(base),
		}, true
	case output.Mentions(rateLimitText):
		return contracts.ProbeReport{State: contracts.HealthDegraded, Detail: contracts.Notice{Code: contracts.CodeHealthRateLimited}}, true
	case err != nil:
		return health.CommandFailure(ctx, err), true
	case output.IsStdoutCut:
		return health.Unreachable(contracts.HealthDown, reasonOutputTooLarge), true
	}
	return health.Unreachable(contracts.HealthDown, reasonTurnFailed), true
}

func isAnsweredTurn(output child.Output) bool {
	var event cursorEvent
	if output.IsStdoutCut || json.Unmarshal([]byte(output.Stdout), &event) != nil {
		return false
	}
	return event.Type == cursorEventResult && !event.IsError
}

func loginRemedy(base []string) contracts.Notice {
	return contracts.Notice{Code: contracts.CodeHealthRemedyRun, Args: []contracts.Arg{contracts.Text("Command", base[0]+" login")}}
}
