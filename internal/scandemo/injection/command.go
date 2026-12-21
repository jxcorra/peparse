package injection

import (
	"net/http"
	"os/exec"
)

var allowedScripts = map[string]string{
	"date":   "date -u",
	"uptime": "uptime",
}

// CASE: INJ-CMD-1 | bad | query parameter concatenated into sh -c
func CommandShellBad(w http.ResponseWriter, r *http.Request) {
	msg := r.URL.Query().Get("msg")

	done(w, exec.Command("sh", "-c", "echo "+msg).Run())
}

// CASE: INJ-CMD-2 | bad | query parameter chooses the binary to run
func CommandNameBad(w http.ResponseWriter, r *http.Request) {
	tool := r.URL.Query().Get("tool")

	done(w, exec.Command(tool, "--version").Run())
}

// CASE: INJ-CMD-3 | good | no shell, value is one argument after "--"
func CommandArgGood(w http.ResponseWriter, r *http.Request) {
	msg := r.URL.Query().Get("msg")

	done(w, exec.Command("echo", "--", msg).Run())
}

// CASE: INJ-CMD-4 | good | sh -c runs a constant picked from an allowlist
func CommandAllowlistGood(w http.ResponseWriter, r *http.Request) {
	script, ok := allowedScripts[r.URL.Query().Get("action")]
	if !ok {
		http.Error(w, "unknown action", http.StatusBadRequest)
		return
	}

	done(w, exec.Command("sh", "-c", script).Run())
}
