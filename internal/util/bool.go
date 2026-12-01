package util

import "strings"

// ParseBool parses a string into a boolean with flexible truthy/falsy representations.
// Returns true for "true", "1", "yes", "on", "t" (case-insensitive).
// Returns false for "false", "0", "no", "off", "f" (case-insensitive).
// If value is empty or unrecognized, it returns fallback (or false if no fallback provided).
func ParseBool(val string, fallback ...bool) bool {
	fb := false
	if len(fallback) > 0 {
		fb = fallback[0]
	}

	v := strings.TrimSpace(strings.ToLower(val))
	if v == "" {
		return fb
	}

	switch v {
	case "true", "1", "yes", "on", "t":
		return true
	case "false", "0", "no", "off", "f":
		return false
	default:
		return fb
	}
}

// IsTruthy returns true if the string represents a positive boolean value ("true", "1", "yes", "on", "t").
func IsTruthy(val string) bool {
	return ParseBool(val, false)
}
