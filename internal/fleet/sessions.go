package fleet

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// ListBrokerSessions returns the session names the taia broker lists, using
// the first column of `taia broker sessions` as busy.sh does. It sends
// nothing to the broker; it only asks for the list.
func ListBrokerSessions(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, "taia", "broker", "sessions").CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("taia broker sessions: %s", msg)
	}
	return ParseSessionNames(string(out)), nil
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
