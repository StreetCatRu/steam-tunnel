package healthcheck

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// Result holds the outcome of a health check.
type Result struct {
	Domain   string
	Status   string // "ok" or "fail"
	Latency  time.Duration
	HTTPCode int
	Err      error
}

// Check sends an HTTP GET to the given domain and returns the result.
// It tries http:// first, then https:// if that fails.
func Check(domain string, timeout time.Duration) Result {
	if domain == "" {
		return Result{
			Domain: domain,
			Status: "fail",
			Err:    fmt.Errorf("empty domain"),
		}
	}

	client := &http.Client{
		Timeout: timeout,
	}

	// Try http:// first, then https://
	for _, scheme := range []string{"http://", "https://"} {
		start := time.Now()
		url := scheme + domain
		resp, err := client.Get(url)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			return Result{
				Domain:   domain,
				Status:   "ok",
				Latency:  time.Since(start),
				HTTPCode: resp.StatusCode,
			}
		}
	}

	return Result{
		Domain:  domain,
		Status:  "fail",
		Latency: timeout,
		Err:     fmt.Errorf("both http and https failed for %s", domain),
	}
}
