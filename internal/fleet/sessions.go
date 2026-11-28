package fleet

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// BrokerSessions returns the raw output of `taia broker sessions`. It is a
// variable so tests can substitute a fake listing; the default runs taia and
// sends nothing to the broker beyond the list request.
var BrokerSessions = func(ctx context.Context) (string, error) {
	// Only stdout carries the listing; stderr is kept for the error message,
	// as busy.sh drops it with 2>/dev/null.
	cmd := exec.CommandContext(ctx, "taia", "broker", "sessions")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("taia broker sessions: %s", msg)
	}
	return string(out), nil
}

// ListBrokerSessions returns the session names the broker lists, taking the
// first column of each line as busy.sh does.
func ListBrokerSessions(ctx context.Context) ([]string, error) {
	out, err := BrokerSessions(ctx)
	if err != nil {
		return nil, err
	}
	return ParseSessionNames(out), nil
}

// ParseSessionNames takes the first whitespace-separated field of each
// non-blank line of broker output.
func ParseSessionNames(out string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			names = append(names, fields[0])
		}
	}
	return names
}
