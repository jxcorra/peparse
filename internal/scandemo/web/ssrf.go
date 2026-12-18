package web

import (
	"net/http"
	"net/url"
)

var upstreams = map[string]string{
	"status":  "https://status.example.com/api/v1/status",
	"billing": "https://billing.example.com/api/v1/health",
}

// CASE: WEB-SSRF-1 | bad | whole URL taken from a query parameter
func SSRFFullURLBad(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get(r.URL.Query().Get("url"))
	if err != nil {
		http.Error(w, "upstream failed", http.StatusBadGateway)
		return
	}

	_ = resp.Body.Close()

	w.WriteHeader(http.StatusNoContent)
}

// CASE: WEB-SSRF-2 | bad | host taken from a query parameter
func SSRFHostBad(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://" + r.URL.Query().Get("host") + "/status")
	if err != nil {
		http.Error(w, "upstream failed", http.StatusBadGateway)
		return
	}

	_ = resp.Body.Close()

	w.WriteHeader(http.StatusNoContent)
}

// CASE: WEB-SSRF-3 | good | constant URL picked from an allowlist
func SSRFAllowlistGood(w http.ResponseWriter, r *http.Request) {
	target, ok := upstreams[r.URL.Query().Get("service")]
	if !ok {
		http.Error(w, "unknown service", http.StatusBadRequest)
		return
	}

	resp, err := http.Get(target)
	if err != nil {
		http.Error(w, "upstream failed", http.StatusBadGateway)
		return
	}

	_ = resp.Body.Close()

	w.WriteHeader(http.StatusNoContent)
}

// CASE: WEB-SSRF-4 | good | scheme and host checked against a fixed value
func SSRFHostCheckedGood(w http.ResponseWriter, r *http.Request) {
	target, err := url.Parse(r.URL.Query().Get("url"))
	if err != nil || target.Scheme != "https" || target.Host != "api.example.com" {
		http.Error(w, "url not allowed", http.StatusBadRequest)
		return
	}

	resp, err := http.Get(target.String())
	if err != nil {
		http.Error(w, "upstream failed", http.StatusBadGateway)
		return
	}

	_ = resp.Body.Close()

	w.WriteHeader(http.StatusNoContent)
}
