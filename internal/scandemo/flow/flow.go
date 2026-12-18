// Package flow is part of a scanner benchmark. It routes the same command
// injection through different language features to compare analysis depth.
// DO NOT MERGE, DO NOT USE.
package flow

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/jxcorra/peparse/internal/scandemo/flow/sink"
	"github.com/jxcorra/peparse/internal/scandemo/flow/source"
	"github.com/jxcorra/peparse/internal/scandemo/flow/transform"
)

const dangerousFeatureEnabled = false

var safeToken = regexp.MustCompile(`^[a-z0-9]{1,32}$`)

type job struct {
	Label  string
	Script string
}

type runner interface {
	Run(script string) error
}

type shellRunner struct{}

// CASE: FLOW-IFACE-1 | bad | sink reached through an interface method
func (shellRunner) Run(script string) error {
	return exec.Command("sh", "-c", script).Run()
}

func done(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, "request failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CrossPackageBad drives case FLOW-XPKG-1; the sink is in the sink package.
func CrossPackageBad(w http.ResponseWriter, r *http.Request) {
	message := transform.Normalize(source.Param(r, "msg"))

	done(w, sink.Shell("echo "+message))
}

// CrossPackageGood drives case FLOW-XPKG-2; the sink is in the sink package.
func CrossPackageGood(w http.ResponseWriter, r *http.Request) {
	message := transform.Normalize(source.Param(r, "msg"))

	done(w, sink.EchoArg(message))
}

// InterfaceBad drives case FLOW-IFACE-1; the sink is in shellRunner.Run.
func InterfaceBad(w http.ResponseWriter, r *http.Request) {
	var target runner = shellRunner{}

	done(w, target.Run("echo "+r.URL.Query().Get("msg")))
}

// CASE: FLOW-FIELD-1 | bad | tainted value stored in a struct field
func StructFieldBad(w http.ResponseWriter, r *http.Request) {
	task := job{Label: "user", Script: "echo " + r.URL.Query().Get("msg")}

	done(w, exec.Command("sh", "-c", task.Script).Run())
}

// CASE: FLOW-FIELD-2 | good | tainted value sits in a different field
func StructFieldGood(w http.ResponseWriter, r *http.Request) {
	task := job{Label: r.URL.Query().Get("msg"), Script: "date -u"}

	done(w, exec.Command("sh", "-c", task.Script).Run())
}

// CASE: FLOW-CHAN-1 | bad | tainted value passed through a goroutine and channel
func ChannelBad(w http.ResponseWriter, r *http.Request) {
	scripts := make(chan string, 1)

	go func() {
		scripts <- "echo " + r.URL.Query().Get("msg")
	}()

	done(w, exec.Command("sh", "-c", <-scripts).Run())
}

// CASE: FLOW-CLOS-1 | bad | tainted value captured and returned by a closure
func ClosureBad(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("msg")

	script := func() string {
		return "echo " + message
	}

	done(w, exec.Command("sh", "-c", script()).Run())
}

// CASE: FLOW-MAP-1 | bad | tainted value stored in a map
func MapBad(w http.ResponseWriter, r *http.Request) {
	settings := map[string]string{}
	settings["script"] = "echo " + r.URL.Query().Get("msg")

	done(w, exec.Command("sh", "-c", settings["script"]).Run())
}

// CASE: FLOW-MAP-2 | good | tainted value sits under a different map key
func MapGood(w http.ResponseWriter, r *http.Request) {
	settings := map[string]string{}
	settings["label"] = r.URL.Query().Get("msg")
	settings["script"] = "date -u"

	done(w, exec.Command("sh", "-c", settings["script"]).Run())
}

// CASE: FLOW-FILE-1 | bad | tainted value written to a file and read back
func FileRoundTripBad(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(os.TempDir(), "scandemo-script")

	if err := os.WriteFile(path, []byte("echo "+r.URL.Query().Get("msg")), 0o600); err != nil {
		done(w, err)
		return
	}

	script, err := os.ReadFile(path)
	if err != nil {
		done(w, err)
		return
	}

	done(w, exec.Command("sh", "-c", string(script)).Run())
}

// CASE: FLOW-GUARD-1 | good | value checked against a strict pattern first
func ValidatedGood(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("msg")
	if !safeToken.MatchString(message) {
		http.Error(w, "bad message", http.StatusBadRequest)
		return
	}

	done(w, exec.Command("sh", "-c", "echo "+message).Run())
}

// CASE: FLOW-NUM-1 | good | value converted to an integer and back
func NumericGood(w http.ResponseWriter, r *http.Request) {
	seconds, err := strconv.Atoi(r.URL.Query().Get("seconds"))
	if err != nil || seconds < 0 || seconds > 5 {
		http.Error(w, "bad seconds", http.StatusBadRequest)
		return
	}

	done(w, exec.Command("sh", "-c", "sleep "+strconv.Itoa(seconds)).Run())
}

// CASE: FLOW-DEAD-1 | good | sink sits behind a constant false condition
func DeadCodeGood(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("msg")

	if dangerousFeatureEnabled {
		done(w, exec.Command("sh", "-c", "echo "+message).Run())
		return
	}

	done(w, nil)
}

// CASE: FLOW-OVER-1 | good | tainted variable overwritten before the sink
func OverwrittenGood(w http.ResponseWriter, r *http.Request) {
	script := r.URL.Query().Get("msg")
	if len(script) > 64 {
		http.Error(w, "too long", http.StatusBadRequest)
		return
	}

	script = "date -u"

	done(w, exec.Command("sh", "-c", script).Run())
}
