package errs

import (
	"io"
	"strings"
	"testing"
)

func TestHintError(t *testing.T) {
	h := &Hint{
		What: "something went wrong",
		Why:  "because of X",
	}
	errMsg := h.Error()
	if errMsg != "something went wrong: because of X" {
		t.Errorf("Error() = %q, want %q", errMsg, "something went wrong: because of X")
	}

	h2 := &Hint{
		What: "just an error",
	}
	if h2.Error() != "just an error" {
		t.Errorf("Error() without Why = %q, want %q", h2.Error(), "just an error")
	}
}

func TestHintUnwrap(t *testing.T) {
	cause := io.EOF
	h := &Hint{
		What: "wrapped",
		Err:  cause,
	}
	if h.Unwrap() != cause {
		t.Error("Unwrap() should return the wrapped error")
	}
}

func TestHintFormat(t *testing.T) {
	h := &Hint{
		What: "config not found",
		Why:  "file missing",
		Do:   "run init",
	}
	formatted := h.Format()
	if !strings.Contains(formatted, "error: config not found") {
		t.Errorf("Format() missing 'error:' prefix: %s", formatted)
	}
	if !strings.Contains(formatted, "why: file missing") {
		t.Errorf("Format() missing 'why:' line: %s", formatted)
	}
	if !strings.Contains(formatted, "fix: run init") {
		t.Errorf("Format() missing 'fix:' line: %s", formatted)
	}
}

func TestHintFormatNoWhy(t *testing.T) {
	h := &Hint{
		What: "error",
		Do:   "fix it",
	}
	formatted := h.Format()
	if strings.Contains(formatted, "why:") {
		t.Error("Format() should not contain 'why:' when Why is empty")
	}
	if !strings.Contains(formatted, "fix: fix it") {
		t.Errorf("Format() missing 'fix:' line: %s", formatted)
	}
}

func TestNoConfig(t *testing.T) {
	h := NoConfig()
	if h.What != "config.toml not found" {
		t.Errorf("NoConfig().What = %q, want %q", h.What, "config.toml not found")
	}
	if h.Do != "run: steam-tunnel init" {
		t.Errorf("NoConfig().Do = %q, want %q", h.Do, "run: steam-tunnel init")
	}
}

func TestSingBoxNotFound(t *testing.T) {
	h := SingBoxNotFound()
	if !strings.Contains(h.What, "sing-box") {
		t.Errorf("SingBoxNotFound().What should mention sing-box: %s", h.What)
	}
}

func TestAlreadyRunning(t *testing.T) {
	h := AlreadyRunning()
	if h.What != "tunnel is already running" {
		t.Errorf("AlreadyRunning().What = %q, want %q", h.What, "tunnel is already running")
	}
	if h.Do != "run: steam-tunnel down first" {
		t.Errorf("AlreadyRunning().Do = %q, want %q", h.Do, "run: steam-tunnel down first")
	}
}

func TestNotRunning(t *testing.T) {
	h := NotRunning()
	if h.What != "tunnel is not running" {
		t.Errorf("NotRunning().What = %q, want %q", h.What, "tunnel is not running")
	}
}

func TestStalePID(t *testing.T) {
	h := StalePID()
	if !strings.Contains(h.What, "stale") {
		t.Errorf("StalePID().What should mention stale: %s", h.What)
	}
}

func TestSingBoxFatalConnectionRefused(t *testing.T) {
	h := SingBoxFatal("[2024-01-01 00:00:00] connection refused to server")
	if !strings.Contains(h.What, "server refused") {
		t.Errorf("SingBoxFatal(connection refused) unexpected hint: %s", h.What)
	}
	if !strings.Contains(h.Do, "check server and port") {
		t.Errorf("SingBoxFatal(connection refused) unexpected fix: %s", h.Do)
	}
}

func TestSingBoxFatalTimeout(t *testing.T) {
	h := SingBoxFatal("[2024-01-01 00:00:00] i/o timeout")
	if !strings.Contains(h.What, "timed out") {
		t.Errorf("SingBoxFatal(timeout) unexpected hint: %s", h.What)
	}
}

func TestSingBoxFatalInvalidUUID(t *testing.T) {
	h := SingBoxFatal("[2024-01-01 00:00:00] invalid uuid")
	if !strings.Contains(h.What, "uuid") {
		t.Errorf("SingBoxFatal(uuid) unexpected hint: %s", h.What)
	}
}

func TestSingBoxFatalInvalidPublicKey(t *testing.T) {
	h := SingBoxFatal("[2024-01-01 00:00:00] invalid public key")
	if !strings.Contains(h.What, "public key") {
		t.Errorf("SingBoxFatal(public_key) unexpected hint: %s", h.What)
	}
}

func TestSingBoxFatalReality(t *testing.T) {
	h := SingBoxFatal("[2024-01-01 00:00:00] reality handshake failed")
	if !strings.Contains(h.What, "reality") {
		t.Errorf("SingBoxFatal(reality) unexpected hint: %s", h.What)
	}
}

func TestSingBoxFatalUnknownField(t *testing.T) {
	h := SingBoxFatal("[2024-01-01 00:00:00] unknown field 'foo'")
	if !strings.Contains(h.What, "rejected the generated config") {
		t.Errorf("SingBoxFatal(unknown field) unexpected hint: %s", h.What)
	}
}

func TestSingBoxFatalDefault(t *testing.T) {
	h := SingBoxFatal("[2024-01-01 00:00:00] some random error")
	if !strings.Contains(h.What, "failed to start") {
		t.Errorf("SingBoxFatal(default) unexpected hint: %s", h.What)
	}
}

func TestDownloadFailed(t *testing.T) {
	h := DownloadFailed(io.EOF)
	if !strings.Contains(h.What, "cannot download sing-box") {
		t.Errorf("DownloadFailed().What unexpected: %s", h.What)
	}
	if !strings.Contains(h.Do, "GitHub") {
		t.Errorf("DownloadFailed().Do should mention GitHub: %s", h.Do)
	}
}

func TestEmptyField(t *testing.T) {
	h := EmptyField("server")
	if !strings.Contains(h.What, "server") {
		t.Errorf("EmptyField().What should mention field name: %s", h.What)
	}
}

func TestUnknownMode(t *testing.T) {
	h := UnknownMode("foobar")
	if !strings.Contains(h.What, "foobar") {
		t.Errorf("UnknownMode().What should mention mode: %s", h.What)
	}
}
