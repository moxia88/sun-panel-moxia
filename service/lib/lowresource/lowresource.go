// Package lowresource is the single place that parses
// SUN_PANEL_LOW_RESOURCE_MODE. It lives in a low-level package so global,
// database and icon-search code can all share it without import cycles.
package lowresource

import (
	"os"
	"strings"
)

const EnvName = "SUN_PANEL_LOW_RESOURCE_MODE"

// Parse interprets one raw env value. Accepted true values are
// true/1/yes/on (trimmed, case-insensitive); false/0/no/off and the empty
// string mean off. ok is false for any other non-empty value, which the
// caller should warn about at startup instead of silently ignoring.
func Parse(raw string) (enabled bool, ok bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return false, true
	case "true", "1", "yes", "on":
		return true, true
	case "false", "0", "no", "off":
		return false, true
	default:
		return false, false
	}
}

var enabled, valid = Parse(os.Getenv(EnvName))

// Enabled reports whether low-resource mode is on. The env var is read
// once at process start; changing it requires a restart.
func Enabled() bool { return enabled }

// InvalidValue returns the raw env value when it is non-empty but not a
// recognized boolean, so startup can warn about the typo.
func InvalidValue() string {
	if valid {
		return ""
	}
	return os.Getenv(EnvName)
}
