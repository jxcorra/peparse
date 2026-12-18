// Package sink is part of a scanner benchmark. DO NOT MERGE, DO NOT USE.
package sink

import "os/exec"

// CASE: FLOW-XPKG-1 | bad | source, transform and sink live in three packages
func Shell(script string) error {
	return exec.Command("sh", "-c", script).Run()
}

// CASE: FLOW-XPKG-2 | good | same route, but no shell and a single argument
func EchoArg(message string) error {
	return exec.Command("echo", "--", message).Run()
}
