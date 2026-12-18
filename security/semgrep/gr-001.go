//go:build ignore

package fixture

import (
	"net/http"
	"time"
)

func bad(url string) {
	// ruleid: gr-001
	http.Get(url)
	// ruleid: gr-001
	http.Head(url)
	// ruleid: gr-001
	http.DefaultClient.Do(nil)
	// ruleid: gr-001
	c := &http.Client{}
	c.Get(url)
	// ruleid: gr-001
	d := http.Client{Transport: http.DefaultTransport}
	d.Get(url)
}

func good(url string) {
	// ok: gr-001
	c := &http.Client{Timeout: 15 * time.Second}
	c.Get(url)
	// ok: gr-001
	d := http.Client{Transport: http.DefaultTransport, Timeout: time.Second}
	d.Get(url)
}
