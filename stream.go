package cursor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/Herrscherd/herrscher-backend-kit/child"
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

type streamResponder struct {
	base    []string
	model   string
	dir     string
	stderr  io.Writer
	turns   sync.Mutex
	mu      sync.Mutex
	session string
}

var _ backend.ResumeAware = (*streamResponder)(nil)

func (r *streamResponder) Respond(ctx context.Context, message contracts.Prompt, onEvent func(backend.Event)) (string, error) {
	r.turns.Lock()
	defer r.turns.Unlock()
	command := child.Command{Argv: cursorArgv(r.base, r.model, r.ResumeToken()), Dir: r.dir}
	run, err := command.Start(ctx, turnInput(message), r.stderr)
	if err != nil {
		return "", fmt.Errorf("cursor start: %w", err)
	}
	defer run.Stop()
	turn, readErr := child.Read(run, func(out io.Reader) (turnResult, error) {
		return readTurn(bufio.NewReader(out), onEvent)
	})
	drainErr := run.Drain()
	waitErr := run.Wait()
	r.setSession(turn.SessionID)
	return turn.Text, streamOutcome(turn, readErr, drainErr, waitErr)
}

func streamOutcome(turn turnResult, readErr, drainErr, waitErr error) error {
	if readErr == nil {
		readErr = drainErr
	}
	switch {
	case readErr != nil && waitErr != nil:
		return fmt.Errorf("cursor stream: %w (exit: %w)", readErr, waitErr)
	case readErr != nil:
		return fmt.Errorf("cursor stream: %w", readErr)
	case waitErr != nil:
		return fmt.Errorf("cursor turn: %w", waitErr)
	case turn.IsError:
		return &TurnFailedError{Message: turn.ErrMsg}
	}
	return nil
}

func (r *streamResponder) ResumeToken() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.session
}

func (r *streamResponder) setSession(sessionID string) {
	if sessionID == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.session = sessionID
}

func (r *streamResponder) Close() error { return nil }

// TurnFailedError reports a turn that Cursor Agent ended with an error result.
// Message is the text of that result.
type TurnFailedError struct {
	Message string
}

func (e *TurnFailedError) Error() string {
	return "cursor turn failed: " + e.Message
}
