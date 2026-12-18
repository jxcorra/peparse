//go:build ignore

package fixture

import (
	"io"
	"net/http"

	"golang.org/x/net/html"
)

const maxBody = 10 << 20

func bad(response *http.Response) {
	// ruleid: gr-002
	html.NewTokenizer(response.Body)
	// ruleid: gr-002
	io.ReadAll(response.Body)
	// ruleid: gr-002
	html.Parse(response.Body)
}

func good(response *http.Response) {
	// ok: gr-002
	html.NewTokenizer(io.LimitReader(response.Body, maxBody))
	// ok: gr-002
	io.ReadAll(io.LimitReader(response.Body, maxBody))
}
