package cursor

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/Herrscherd/herrscher-backend-kit/child"
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const (
	defaultDiscoverCmd = "agent"
	authRequiredText   = "authentication required"
	defaultMarker      = "default"
)

var modelIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func discover(ctx context.Context, access plugin.DiscoveryAccess) ([]contracts.ModelSpec, error) {
	if !access.Policy.Allows(contracts.RouteNative) {
		return nil, nil
	}
	command := strings.TrimSpace(access.Getenv("CURSOR_CMD"))
	if command == "" {
		command = defaultDiscoverCmd
	}
	output, runErr := child.Command{Argv: []string{command, "models"}}.Capture(ctx, "", child.CaptureLimit)
	if output.Mentions(authRequiredText) {
		return nil, plugin.ErrSignedOut
	}
	if runErr != nil {
		return nil, fmt.Errorf("agent models: %w", runErr)
	}
	if output.IsStdoutCut {
		return nil, &OutputTooLargeError{Limit: child.CaptureLimit}
	}
	return parseModelsOutput(output.Stdout), nil
}

func parseModelsOutput(output string) []contracts.ModelSpec {
	var specs []contracts.ModelSpec
	seen := make(map[string]bool)
	for _, line := range strings.Split(child.StripANSI(output), "\n") {
		spec, ok := parseModelLine(strings.TrimSpace(line))
		if !ok || seen[spec.ID] {
			continue
		}
		seen[spec.ID] = true
		specs = append(specs, spec)
	}
	return specs
}

func parseModelLine(line string) (contracts.ModelSpec, bool) {
	before, after, labelled := strings.Cut(line, " - ")
	if !labelled {
		return contracts.ModelSpec{}, false
	}
	modelID := strings.TrimSpace(before)
	if !isModelID(modelID) {
		return contracts.ModelSpec{}, false
	}
	name := splitMarker(after)
	return contracts.ModelSpec{ID: modelID, Label: name.label, Arg: modelID, Route: contracts.RouteNative, Default: strings.Contains(strings.ToLower(name.marker), defaultMarker)}, true
}

func isModelID(modelID string) bool {
	if !modelIDPattern.MatchString(modelID) {
		return false
	}
	return strings.ToLower(modelID) == modelID || strings.ContainsAny(modelID, "0123456789-")
}

type markedName struct {
	label  string
	marker string
}

func splitMarker(text string) markedName {
	text = strings.TrimSpace(text)
	index := strings.LastIndex(text, " (")
	if index < 0 || !strings.HasSuffix(text, ")") {
		return markedName{label: text}
	}
	return markedName{label: strings.TrimSpace(text[:index]), marker: text[index:]}
}
