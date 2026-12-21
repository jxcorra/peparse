package files

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// CASE: FILE-PT-1 | bad | query parameter joined onto the base directory
func PathTraversalBad(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	_, err := os.ReadFile(filepath.Join(baseDir, name))
	done(w, err)
}

// CASE: FILE-PT-2 | bad | filepath.Clean on a relative path keeps leading ".."
func PathTraversalCleanBad(w http.ResponseWriter, r *http.Request) {
	name := filepath.Clean(r.URL.Query().Get("name"))

	_, err := os.ReadFile(filepath.Join(baseDir, name))
	done(w, err)
}

// CASE: FILE-PT-3 | good | cleaning a rooted path removes every ".."
func PathTraversalRootedCleanGood(w http.ResponseWriter, r *http.Request) {
	name := filepath.Clean("/" + r.URL.Query().Get("name"))

	_, err := os.ReadFile(filepath.Join(baseDir, name))
	done(w, err)
}

// CASE: FILE-PT-4 | good | only the final path element is used
func PathTraversalBaseGood(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.URL.Query().Get("name"))
	if name == "." || name == ".." || name == string(filepath.Separator) {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}

	_, err := os.ReadFile(filepath.Join(baseDir, name))
	done(w, err)
}

// CASE: FILE-PT-5 | good | joined path must stay under the base directory
func PathTraversalPrefixGood(w http.ResponseWriter, r *http.Request) {
	full := filepath.Join(baseDir, r.URL.Query().Get("name"))
	if !strings.HasPrefix(full, baseDir+string(filepath.Separator)) {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}

	_, err := os.ReadFile(full)
	done(w, err)
}
