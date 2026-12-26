package cursor

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func fakeCursorWithVersion(t *testing.T, version string) contracts.ProbeAccess {
	t.Helper()
	binary := fakeCursorAgent(t, `if [ "$1" = --version ]; then printf '%s\n' '`+version+`'; exit 0; fi
if [ "$1" = status ]; then printf '%s\n' '`+statusSignedIn+`'; exit 0; fi
exit 1`)
	return contracts.ProbeAccess{Config: contracts.PluginConfig{Settings: map[string]string{"cmd": binary}}}
}

func TestProbeReportsTheVersionTheCLIPrints(t *testing.T) {
	report := runProbe(t, fakeCursorWithVersion(t, "2026.05.04-abc1234"))
	if report.State != contracts.HealthOK || report.Version != "2026.05.04" {
		t.Fatalf("report = %+v, want OK with version 2026.05.04", report)
	}
}

func TestProbeVersionIsEmptyWhenTheOutputHasNoNumber(t *testing.T) {
	report := runProbe(t, fakeCursorWithVersion(t, "unexpected"))
	if report.State != contracts.HealthOK || report.Version != "" {
		t.Fatalf("report = %+v, want OK with no version", report)
	}
}
