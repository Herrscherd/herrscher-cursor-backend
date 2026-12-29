package cursor

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

var errPipeBroken = errors.New("pipe broke")

func TestStreamOutcomeReturnsDrainError(t *testing.T) {
	err := streamOutcome(turnResult{Text: "ok"}, nil, errPipeBroken, nil)
	if !errors.Is(err, errPipeBroken) {
		t.Fatalf("streamOutcome error = %v, want %v", err, errPipeBroken)
	}
}

func TestRespondStopsChildAfterOverlongLine(t *testing.T) {
	stub := writeStubScript(t, fmt.Sprintf("cat > /dev/null\nhead -c %d /dev/zero\nexec sleep 600", 2*maxStreamLine))
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	engine, err := NewBackend(ctx, Config{Kind: BackendKindStream, Cmd: stub})
	if err != nil {
		t.Fatal(err)
	}

	_, err = engine.Respond(ctx, contracts.Prompt{Content: "hi"}, nil)
	if _, ok := errors.AsType[*LineTooLongError](err); !ok {
		t.Fatalf("err = %v, want a line too long error", err)
	}
	if ctx.Err() != nil {
		t.Fatalf("Respond waited for the child until the deadline: %v", ctx.Err())
	}
}

func TestResumeTokenReturnsWhileTurnRuns(t *testing.T) {
	stub := writeStubScript(t, `cat > /dev/null
printf '{"type":"assistant","message":{"content":[{"type":"text","text":"working"}]}}\n'
printf '{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"sess-2"}\n'`)
	engine, err := NewBackend(t.Context(), Config{Kind: BackendKindStream, Cmd: stub, ResumeID: "sess-1"})
	if err != nil {
		t.Fatal(err)
	}
	r, ok := engine.(*streamResponder)
	if !ok {
		t.Fatalf("backend is %T, want *streamResponder", engine)
	}

	var during string
	tokens := make(chan string, 1)
	_, err = r.Respond(t.Context(), contracts.Prompt{Content: "hi"}, func(event backend.Event) {
		if event.Kind != "text" {
			return
		}
		go func() { tokens <- r.ResumeToken() }()
		select {
		case during = <-tokens:
		case <-time.After(5 * time.Second):
			t.Fatal("ResumeToken blocked behind the running turn")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if during != "sess-1" {
		t.Fatalf("ResumeToken during the turn = %q, want the previous sess-1", during)
	}
	if got := r.ResumeToken(); got != "sess-2" {
		t.Fatalf("ResumeToken after the turn = %q, want sess-2", got)
	}
}
