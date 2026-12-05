package healthcheck

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// httptest uses http://, strip scheme and use raw address
	domain := srv.Listener.Addr().String()
	r := Check(domain, 2*time.Second)

	if r.Status != "ok" {
		t.Errorf("status = %q, want %q", r.Status, "ok")
	}
	if r.HTTPCode != 200 {
		t.Errorf("http_code = %d, want 200", r.HTTPCode)
	}
	if r.Latency < 0 {
		t.Errorf("latency = %v, should not be negative", r.Latency)
	}
}

func TestCheckFail(t *testing.T) {
	// Non-routable address
	r := Check("192.0.2.1:19999", 500*time.Millisecond)

	if r.Status != "fail" {
		t.Errorf("status = %q, want %q", r.Status, "fail")
	}
	if r.Err == nil {
		t.Error("error should not be nil for failed check")
	}
}

func TestCheckEmptyDomain(t *testing.T) {
	r := Check("", 1*time.Second)

	if r.Status != "fail" {
		t.Errorf("status = %q, want %q", r.Status, "fail")
	}
}
