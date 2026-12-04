package errs

import (
	"fmt"
	"strings"
)


type Hint struct {
	What string 
	Why  string 
	Do   string 
	Err  error  
}

func (h *Hint) Error() string {
	if h.Why != "" {
		return fmt.Sprintf("%s: %s", h.What, h.Why)
	}
	return h.What
}

func (h *Hint) Unwrap() error { return h.Err }


func (h *Hint) Format() string {
	var b strings.Builder
	b.WriteString("error: ")
	b.WriteString(h.What)
	b.WriteString("\n")
	if h.Why != "" {
		b.WriteString("  why: ")
		b.WriteString(h.Why)
		b.WriteString("\n")
	}
	if h.Do != "" {
		b.WriteString("  fix: ")
		b.WriteString(h.Do)
		b.WriteString("\n")
	}
	return b.String()
}



func NoConfig() *Hint {
	return &Hint{
		What: "config.toml not found",
		Do:   "run: steam-tunnel init",
	}
}

func EmptyField(field string) *Hint {
	return &Hint{
		What: fmt.Sprintf("config field %q is empty", field),
		Do:   "edit config.toml and fill it, or run: steam-tunnel init",
	}
}

func UnknownMode(mode string) *Hint {
	return &Hint{
		What: fmt.Sprintf("unknown mode %q", mode),
		Do:   `set mode = "split" or mode = "fragment" in config.toml`,
	}
}

func SingBoxNotFound() *Hint {
	return &Hint{
		What: "sing-box binary not found",
		Do:   "place sing-box.exe next to steam-tunnel.exe, or enable auto-download (v0.2)",
	}
}

func SingBoxStartFailed(err error) *Hint {
	return &Hint{
		What: "cannot start sing-box",
		Why:  err.Error(),
		Do:   "check that sing-box.exe is not blocked by antivirus and config is valid",
		Err:  err,
	}
}

func SingBoxFatal(logLine string) *Hint {
	
	low := strings.ToLower(logLine)
	switch {
	case strings.Contains(low, "connection refused"):
		return &Hint{
			What: "server refused connection",
			Why:  "server/port in config.toml is wrong, or the server is down",
			Do:   "check server and port in config.toml; for split mode make sure Xray is running on the VPS",
		}
	case strings.Contains(low, "i/o timeout") || strings.Contains(low, "timeout"):
		return &Hint{
			What: "connection timed out",
			Why:  "server unreachable, or DPI drops the connection",
			Do:   "check server address; try mode = \"fragment\" if the server is blocked",
		}
	case strings.Contains(low, "invalid uuid") || strings.Contains(low, "uuid"):
		return &Hint{
			What: "invalid or rejected uuid",
			Why:  "uuid in config.toml does not match the server",
			Do:   "copy uuid from the server config or from your vless:// link",
		}
	case strings.Contains(low, "invalid public key") || strings.Contains(low, "public_key"):
		return &Hint{
			What: "invalid reality public key",
			Why:  "public_key in config.toml is wrong (must be base64url, 43 chars)",
			Do:   "copy public_key from the server (xray x25519) or from your vless:// link",
		}
	case strings.Contains(low, "reality"):
		return &Hint{
			What: "reality handshake failed",
			Why:  "server_name/short_id/public_key mismatch",
			Do:   "check sni, short_id and public_key in config.toml against the server",
		}
	case strings.Contains(low, "unknown field"):
		return &Hint{
			What: "sing-box rejected the generated config",
			Why:  logLine,
			Do:   "this is a bug in steam-tunnel; report it with the output of: steam-tunnel up --dry-run",
		}
	default:
		return &Hint{
			What: "sing-box failed to start",
			Why:  logLine,
			Do:   "run with --verbose to see full log; check config.toml",
		}
	}
}

func NotRunning() *Hint {
	return &Hint{
		What: "tunnel is not running",
		Do:   "run: steam-tunnel up",
	}
}

func StalePID() *Hint {
	return &Hint{
		What: "tunnel is not running (stale pid file removed)",
		Do:   "run: steam-tunnel up",
	}
}

func AlreadyRunning() *Hint {
	return &Hint{
		What: "tunnel is already running",
		Do:   "run: steam-tunnel down first",
	}
}

func DownloadFailed(err error) *Hint {
	return &Hint{
		What: "cannot download sing-box",
		Why:  err.Error(),
		Do:   "check internet connection; if GitHub is blocked, download sing-box.exe manually from https://github.com/SagerNet/sing-box/releases and place it next to steam-tunnel.exe",
		Err:  err,
	}
}