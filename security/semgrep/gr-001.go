//go:build ignore

package fixture

import (
	"net/http"
	"time"
)

const target = "https://example.com/"

func bad() {
	// ruleid: gr-001
	http.Get(target)
	// ruleid: gr-001
	http.Head(target)
	// ruleid: gr-001
	http.DefaultClient.Do(nil)
	// ruleid: gr-001
	c := &http.Client{}
	c.Get(target)
	// ruleid: gr-001
	d := http.Client{Transport: http.DefaultTransport}
	d.Get(target)
}

func good() {
	// ok: gr-001
	c := &http.Client{Timeout: 15 * time.Second}
	c.Get(target)
	// ok: gr-001
	d := http.Client{Transport: http.DefaultTransport, Timeout: time.Second}
	d.Get(target)
}
