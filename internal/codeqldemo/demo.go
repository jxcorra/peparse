// Package codeqldemo contains a deliberately vulnerable handler used only to
// demonstrate CodeQL pull request checks. DO NOT MERGE.
package codeqldemo

import (
	"net/http"
	"os/exec"
)

// Handler runs a shell command built from an untrusted query parameter.
// This is a command injection (CWE-78) that CodeQL should flag.
func Handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("file")

	out, err := exec.Command("sh", "-c", "file "+name).CombinedOutput()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, _ = w.Write(out)
}
