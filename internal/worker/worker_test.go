package worker

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRefuseInternal(t *testing.T) {
	for _, address := range []string{"127.0.0.1:80", "10.0.0.1:80", "192.168.1.1:443", "169.254.169.254:80", "[::1]:80", "[fd00::1]:80", "0.0.0.0:80", "0.1.2.3:80", "100.100.100.200:80", "198.18.0.1:80", "224.0.0.1:80", "255.255.255.255:80", "[64:ff9b::a00:1]:80", "[ff02::1]:80"} {
		if err := refuseInternal("tcp", address, nil); err == nil {
			t.Errorf("address %s must be refused", address)
		}
	}

	if err := refuseInternal("tcp", "93.184.216.34:443", nil); err != nil {
		t.Errorf("public address must be allowed: %v", err)
	}
}

func TestHostOf(t *testing.T) {
	if host := hostOf("https://user:secret@somesite1.com/path?token=secret"); host != "somesite1.com" {
		t.Errorf("unexpected host %s", host)
	}
}

func TestClientRefusesLoopback(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	response, err := client.Get(server.URL)
	if err == nil {
		_ = response.Body.Close()
		t.Fatal("request to loopback must be refused")
	}
	if !strings.Contains(err.Error(), "refusing to connect to internal address") {
		t.Errorf("unexpected error: %v", err)
	}
}
