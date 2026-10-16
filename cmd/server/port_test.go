package main

import (
	"strings"
	"testing"
)

func TestValidatePort(t *testing.T) {
	t.Run("valid ports pass", func(t *testing.T) {
		for _, port := range []string{"8080", "80", "65535", "3000"} {
			if err := validatePort(port); err != nil {
				t.Errorf("validatePort(%q) error = %v, want nil", port, err)
			}
		}
	})

	t.Run("invalid ports refuse with a message naming the port", func(t *testing.T) {
		for _, port := range []string{"", "abc", "80.5", "-1", "0", "65536", "99999999", " 8080", "8080 "} {
			err := validatePort(port)
			if err == nil {
				t.Errorf("validatePort(%q) error = nil, want an error", port)
				continue
			}
			if !strings.Contains(err.Error(), port) {
				t.Errorf("validatePort(%q) error %q should name the offending port", port, err)
			}
		}
	})
}
