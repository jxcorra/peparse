package web

import (
	"encoding/json"
	"fmt"
	"html"
	htmltemplate "html/template"
	"net/http"
	"os/exec"
	texttemplate "text/template"
)

var (
	textGreeting = texttemplate.Must(texttemplate.New("greeting").Parse("<h1>Hello {{.}}</h1>"))
	htmlGreeting = htmltemplate.Must(htmltemplate.New("greeting").Parse("<h1>Hello {{.}}</h1>"))
)

// CASE: WEB-XSS-1 | bad | query parameter formatted into an HTML response
func XSSReflectedBad(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	_, _ = fmt.Fprintf(w, "<h1>Hello %s</h1>", name)
}

// CASE: WEB-XSS-2 | bad | text/template does not escape HTML
func XSSTextTemplateBad(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	_ = textGreeting.Execute(w, name)
}

// CASE: WEB-XSS-3 | bad | input echoed by a subprocess, content type sniffed as HTML
func XSSSubprocessBad(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	out, err := exec.Command("file", "--", name).Output()
	if err != nil {
		http.Error(w, "request failed", http.StatusInternalServerError)
		return
	}

	_, _ = w.Write(out)
}

// CASE: WEB-XSS-4 | good | value escaped with html.EscapeString
func XSSEscapedGood(w http.ResponseWriter, r *http.Request) {
	name := html.EscapeString(r.URL.Query().Get("name"))

	_, _ = fmt.Fprintf(w, "<h1>Hello %s</h1>", name)
}

// CASE: WEB-XSS-5 | good | html/template escapes by context
func XSSHTMLTemplateGood(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	_ = htmlGreeting.Execute(w, name)
}

// CASE: WEB-XSS-6 | good | plain text response with sniffing disabled
func XSSPlainTextGood(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	_, _ = fmt.Fprint(w, name)
}

// CASE: WEB-XSS-7 | good | value returned as JSON
func XSSJSONGood(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(map[string]string{"name": name})
}
