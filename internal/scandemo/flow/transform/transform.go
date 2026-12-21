// Package transform is part of a scanner benchmark. DO NOT MERGE, DO NOT USE.
package transform

import "strings"

// Normalize trims and lowercases a value. It does not sanitise it.
func Normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
