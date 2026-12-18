package web

import (
	"net/http"
	"net/url"
	"strings"
)

// CASE: WEB-RED-1 | bad | redirect target taken from a query parameter
func OpenRedirectBad(w http.ResponseWriter, r *http.Request) {
	next := r.URL.Query().Get("next")

	http.Redirect(w, r, next, http.StatusFound)
}

// CASE: WEB-RED-2 | good | only local paths are accepted as a target
func OpenRedirectLocalGood(w http.ResponseWriter, r *http.Request) {
	next := r.URL.Query().Get("next")

	target, err := url.Parse(next)
	if err != nil || target.IsAbs() || target.Host != "" ||
		!strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "\\") {
		next = "/"
	}

	http.Redirect(w, r, next, http.StatusFound)
}
