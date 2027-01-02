package cursor

import (
	"encoding/json"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

const (
	mcpTestSecret    = "sk-secret-argument"
	mcpTestCanonical = "mcp__herrscher-memory__recall"
	mcpTestArgs      = `{"providerIdentifier":"herrscher-memory","toolName":"recall","args":{"token":"` + mcpTestSecret + `"}}`
)

func mcpStartedLine(args string) string {
	return `{"type":"tool_call","subtype":"started","call_id":"call-1","tool_call":{"mcpToolCall":{"args":` + args + `}},"session_id":"s"}`
}

func mcpCompletedLine(result string) string {
	return completedLine(`{"mcpToolCall":{"args":` + mcpTestArgs + `,"result":` + result + `}}`)
}

func TestMCPStartCarriesTheCanonicalNameAndNoDetail(t *testing.T) {
	events := toolEvents(readTurnEvents(t, mcpStartedLine(mcpTestArgs)))
	if len(events) != 1 || events[0].ToolCall == nil {
		t.Fatalf("tool events = %+v, want one start with its call", events)
	}
	start := events[0]
	if start.Tool != mcpTestCanonical || start.Detail != "" {
		t.Fatalf("start tool/detail = %q/%q, want %q/none", start.Tool, start.Detail, mcpTestCanonical)
	}
	want := contracts.ToolCall{ID: "call-1", Tool: mcpTestCanonical, State: contracts.ToolCallStarted}
	if encoded(t, *start.ToolCall) != encoded(t, want) {
		t.Fatalf("start call = %+v, want %+v", start.ToolCall, want)
	}
}

func TestMCPArgumentsNeverLeaveTheBackend(t *testing.T) {
	events := readTurnEvents(
		t,
		mcpStartedLine(mcpTestArgs),
		mcpCompletedLine(`{"error":{"message":"denied by the server"}}`),
	)
	for index := range events {
		raw, err := json.Marshal(events[index])
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), mcpTestSecret) {
			t.Fatalf("event %q carries the arguments: %s", events[index].Kind, raw)
		}
	}
}

func TestMCPSuccessEndsUnderTheSameCanonicalName(t *testing.T) {
	events := toolEvents(readTurnEvents(t, mcpStartedLine(mcpTestArgs), mcpCompletedLine(`{"success":{}}`)))
	if len(events) != 2 || events[1].Kind != backend.KindToolDone || events[1].ToolCall == nil {
		t.Fatalf("tool events = %+v, want a start and a tool_done", events)
	}
	done := *events[1].ToolCall
	if done.ID != "call-1" || done.Tool != mcpTestCanonical || done.State != contracts.ToolCallSucceeded || done.Error != "" {
		t.Fatalf("done = %+v, want call-1 of the canonical name succeeded", done)
	}
}

func TestMCPFailureReasonIsTheFirstLineOfItsMessage(t *testing.T) {
	tests := []struct {
		name   string
		result string
		want   string
	}{
		{name: "error message", result: `{"error":{"message":"no such tool"}}`, want: "no such tool"},
		{name: "several lines keep the first", result: `{"error":{"message":"timeout after 30s\nstack: ` + mcpTestSecret + `"}}`, want: "timeout after 30s"},
		{name: "failure with a string", result: `{"failure":"server unreachable"}`, want: "server unreachable"},
		{name: "failure with nothing readable", result: `{"failure":{}}`, want: "failure"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := toolEvents(readTurnEvents(t, mcpStartedLine(mcpTestArgs), mcpCompletedLine(tt.result)))
			if len(events) != 2 || events[1].ToolCall == nil {
				t.Fatalf("tool events = %+v, want a start and a tool_done", events)
			}
			done := *events[1].ToolCall
			if done.Tool != mcpTestCanonical || done.State != contracts.ToolCallFailed || done.Error != tt.want {
				t.Fatalf("done = %+v, want the canonical name failed with error %q", done, tt.want)
			}
		})
	}
}

func TestMCPWithoutServerOrToolKeepsTheRawName(t *testing.T) {
	for name, args := range map[string]string{
		"no server":  `{"toolName":"recall","args":{}}`,
		"no tool":    `{"providerIdentifier":"herrscher-memory","args":{}}`,
		"empty text": `{"providerIdentifier":"","toolName":"recall"}`,
		"not text":   `{"providerIdentifier":7,"toolName":"recall"}`,
		"no args":    `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			events := toolEvents(readTurnEvents(t, mcpStartedLine(args), mcpCompletedLine(`{"success":{}}`)))
			if len(events) != 2 || events[0].Tool != "mcpToolCall" || events[1].ToolCall == nil || events[1].ToolCall.Tool != "mcpToolCall" {
				t.Fatalf("tool events = %+v, want the raw name at start and finish", events)
			}
		})
	}
}

func TestMCPResultNamingAnotherToolIsMalformed(t *testing.T) {
	events := toolEvents(readTurnEvents(
		t,
		mcpStartedLine(mcpTestArgs),
		completedLine(`{"readToolCall":{"args":{"path":"README.md"},"result":{"success":{}}}}`),
	))
	if len(events) != 1 {
		t.Fatalf("tool events = %+v, want the start alone when the result names another tool", events)
	}
}
