package cursor

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/toolcall"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

func withCallID(line, id string) string {
	return strings.Replace(line, "call-1", id, 1)
}

func nonEmptyLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func TestEachBoundWarnsOnceAsItsFirstRefusalPerTurn(t *testing.T) {
	logged := captureLog(t)
	firstTurn := make([]string, 0, toolcall.MaxSeen+1)
	for i := range toolcall.MaxSeen + 1 {
		firstTurn = append(firstTurn, withCallID(readStartedLine, fmt.Sprintf("call-%d", i)))
	}
	readTurnEvents(t, firstTurn...)
	secondTurn := make([]string, 0, toolcall.MaxOpen+1)
	for i := range toolcall.MaxOpen + 1 {
		secondTurn = append(secondTurn, withCallID(readStartedLine, fmt.Sprintf("call-%d", i)))
	}
	readTurnEvents(t, secondTurn...)

	want := []string{
		"bound=max_open limit=256",
		"bound=max_seen limit=4096",
		"bound=max_open limit=256",
	}
	got := nonEmptyLines(logged.String())
	if len(got) != len(want) {
		t.Fatalf("log has %d lines, want %d warnings, one per bound per turn:\n%s", len(got), len(want), logged)
	}
	for i := range want {
		if !strings.Contains(got[i], "level=WARN") || !strings.HasSuffix(got[i], want[i]) {
			t.Fatalf("warning %d = %q, want a WARN ending with %q", i, got[i], want[i])
		}
	}
}

func TestNoBoundWarningWhileNoStartIsRefused(t *testing.T) {
	logged := captureLog(t)
	lines := make([]string, 0, toolcall.MaxOpen)
	for i := range toolcall.MaxOpen {
		lines = append(lines, withCallID(readStartedLine, fmt.Sprintf("call-%d", i)))
	}
	readTurnEvents(t, lines...)
	if logged.Len() != 0 {
		t.Fatalf("log = %q, want none while every start is accepted", logged)
	}
}

func TestCallIDBeyondTheByteBoundNeverOpensACall(t *testing.T) {
	id := strings.Repeat("é", toolcall.MaxIDBytes/2) + "x"
	tools := toolEvents(readTurnEvents(t, withCallID(readStartedLine, id), withCallID(readSucceededLine, id)))
	if len(tools) != 1 || tools[0].Kind != contracts.BackendKindTool || tools[0].Tool != "readToolCall" || tools[0].ToolCall != nil {
		t.Fatalf("tool events = %+v, want the start alone as a bare tool event", tools)
	}
}

func TestCallIDAtTheByteBoundOpensACall(t *testing.T) {
	id := strings.Repeat("é", toolcall.MaxIDBytes/2)
	tools := toolEvents(readTurnEvents(t, withCallID(readStartedLine, id), withCallID(readSucceededLine, id)))
	if len(tools) != 2 || tools[0].ToolCall == nil || tools[0].ToolCall.State != contracts.ToolCallStarted {
		t.Fatalf("tool events = %+v, want a started call for an id of %d bytes", tools, toolcall.MaxIDBytes)
	}
	want := contracts.ToolCall{ID: id, Tool: "readToolCall", State: contracts.ToolCallSucceeded}
	if tools[1].Kind != contracts.BackendKindToolDone || tools[1].ToolCall == nil || !reflect.DeepEqual(*tools[1].ToolCall, want) {
		t.Fatalf("done = %+v, want %+v", tools[1], want)
	}
}

func TestShellWholeNumbersStayWithinTheirRange(t *testing.T) {
	cases := []struct {
		name   string
		result string
		want   string
	}{
		{name: "exit code of minus zero", result: `{"failure":{"exitCode":-0}}`, want: toolResultFailure},
		{name: "exit code just beyond int32", result: `{"failure":{"exitCode":2147483648}}`, want: toolResultFailure},
		{name: "exit code just below int32", result: `{"failure":{"exitCode":-2147483649}}`, want: toolResultFailure},
		{name: "exit code of the int32 maximum", result: `{"failure":{"exitCode":2147483647}}`, want: "exit code 2147483647"},
		{name: "exit code of the int32 minimum", result: `{"failure":{"exitCode":-2147483648}}`, want: "exit code -2147483648"},
		{name: "negative exit code within int32", result: `{"failure":{"exitCode":-1}}`, want: "exit code -1"},
		{name: "timeout of minus zero", result: `{"timeout":{"timeoutMs":-0}}`, want: toolResultTimeout},
		{name: "negative timeout", result: `{"timeout":{"timeoutMs":-1}}`, want: toolResultTimeout},
		{name: "timeout just beyond int32", result: `{"timeout":{"timeoutMs":2147483648}}`, want: toolResultTimeout},
		{name: "timeout of the int32 maximum", result: `{"timeout":{"timeoutMs":2147483647}}`, want: "timeout after 2147483647ms"},
		{name: "timeout of zero", result: `{"timeout":{"timeoutMs":0}}`, want: "timeout after 0ms"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := doneCallOf(t, "shellToolCall", tc.result); got.State != contracts.ToolCallFailed || !reflect.DeepEqual(got.Error, tc.want) {
				t.Fatalf("call = %+v, want a failed call with error %q", got, tc.want)
			}
		})
	}
}

func TestShellVariantWithoutDetailNamesItsResult(t *testing.T) {
	cases := []struct {
		name   string
		result string
		want   string
	}{
		{name: "failure without exit code", result: `{"failure":{}}`, want: toolResultFailure},
		{name: "timeout without milliseconds", result: `{"timeout":{}}`, want: toolResultTimeout},
		{name: "rejection without reason", result: `{"rejected":{}}`, want: toolResultRejected},
		{name: "rejection with an empty reason", result: `{"rejected":{"reason":""}}`, want: toolResultRejected},
		{name: "spawn error without error", result: `{"spawnError":{}}`, want: toolResultSpawnError},
		{name: "spawn error with an empty error", result: `{"spawnError":{"error":""}}`, want: toolResultSpawnError},
		{name: "spawn error with a blank error", result: `{"spawnError":{"error":"\n"}}`, want: toolResultSpawnError},
		{name: "spawn error as a bare string", result: `{"spawnError":""}`, want: toolResultSpawnError},
		{name: "permission denied without error", result: `{"permissionDenied":{}}`, want: toolResultPermissionDenied},
		{name: "permission denied with an empty error", result: `{"permissionDenied":{"error":""}}`, want: toolResultPermissionDenied},
		{name: "permission denied as a bare string", result: `{"permissionDenied":""}`, want: toolResultPermissionDenied},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := doneCallOf(t, "shellToolCall", tc.result); got.State != contracts.ToolCallFailed || !reflect.DeepEqual(got.Error, tc.want) {
				t.Fatalf("call = %+v, want a failed call with error %q", got, tc.want)
			}
		})
	}
}

func TestToolNameAtTheByteBoundOpensACall(t *testing.T) {
	name := strings.Repeat("n", toolcall.MaxNameBytes)
	want := contracts.ToolCall{ID: "call-1", Tool: name, State: contracts.ToolCallSucceeded}
	if got := doneCallOf(t, name, `{"success":{}}`); !reflect.DeepEqual(got, want) {
		t.Fatalf("done call = %+v, want %+v", got, want)
	}
}

func TestToolNameBeyondTheByteBoundNeverOpensACall(t *testing.T) {
	name := strings.Repeat("n", toolcall.MaxNameBytes+1)
	started := fmt.Sprintf(`{"type":"tool_call","subtype":"started","call_id":"call-1","tool_call":{%q:{"args":{"path":"README.md"}}},"session_id":"s"}`, name)
	done := completedLine(fmt.Sprintf(`{%q:{"args":{"path":"README.md"},"result":{"success":{}}}}`, name))
	tools := toolEvents(readTurnEvents(t, started, done, readStartedLine))
	if len(tools) != 2 {
		t.Fatalf("tool events = %+v, want the bare start of the long name and the bare later start, and no done", tools)
	}
	for i := range tools {
		if tools[i].Kind != contracts.BackendKindTool || tools[i].ToolCall != nil {
			t.Fatalf("event %d = %+v, want a bare tool event", i, tools[i])
		}
	}
}

func TestMultibyteToolNameAtTheByteBoundOpensACall(t *testing.T) {
	name := strings.Repeat("é", 128)
	want := contracts.ToolCall{ID: "call-1", Tool: name, State: contracts.ToolCallSucceeded}
	if got := doneCallOf(t, name, `{"success":{}}`); !reflect.DeepEqual(got, want) {
		t.Fatalf("done call = %+v, want %+v", got, want)
	}
}

func TestMultibyteToolNameBeyondTheByteBoundNeverOpensACall(t *testing.T) {
	name := strings.Repeat("é", 128) + "x"
	started := fmt.Sprintf(`{"type":"tool_call","subtype":"started","call_id":"call-1","tool_call":{%q:{"args":{"path":"README.md"}}},"session_id":"s"}`, name)
	done := completedLine(fmt.Sprintf(`{%q:{"args":{"path":"README.md"},"result":{"success":{}}}}`, name))
	tools := toolEvents(readTurnEvents(t, started, done, readStartedLine))
	if len(tools) != 2 {
		t.Fatalf("tool events = %+v, want the bare start of the long name and the bare later start, and no done", tools)
	}
	for i := range tools {
		if tools[i].Kind != contracts.BackendKindTool || tools[i].ToolCall != nil {
			t.Fatalf("event %d = %+v, want a bare tool event", i, tools[i])
		}
	}
}
