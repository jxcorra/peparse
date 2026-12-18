// Package injection is part of a scanner benchmark. It contains deliberately
// vulnerable code next to safe look-alikes. DO NOT MERGE, DO NOT USE.
package injection

import "net/http"

func done(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, "request failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
