// Package source is part of a scanner benchmark. DO NOT MERGE, DO NOT USE.
package source

import "net/http"

// Param returns a query parameter. Used only by the cross-package cases.
func Param(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}
