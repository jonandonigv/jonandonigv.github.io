package main

import (
	"fmt"
	"strconv"
)

// validatePort checks that port can be listened on: a decimal number in the
// dynamic-to-registered range 1–65535. Port 0 (OS-assigned) is rejected: an
// orchestrator must know the port, so listening on a random one is a mistake.
// The error names the offending value so a bad PORT env var is diagnosable
// from a single log line.
func validatePort(port string) error {
	n, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("invalid PORT %q: must be a number", port)
	}
	if n < 1 || n > 65535 {
		return fmt.Errorf("invalid PORT %q: must be between 1 and 65535", port)
	}
	return nil
}
