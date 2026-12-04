package config

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)


type VLESSInfo struct {
	Server    string
	Port      int
	UUID      string
	PublicKey string
	ShortID   string
	SNI       string
}


func ParseVLESS(raw string) (*VLESSInfo, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty link")
	}
	if !strings.HasPrefix(raw, "vless://") {
		return nil, fmt.Errorf("not a vless:// link")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("cannot parse link: %w", err)
	}
	if u.User == nil || u.User.Username() == "" {
		return nil, fmt.Errorf("uuid is missing in link")
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("server is missing in link")
	}

	port := 443
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid port %q", p)
		}
		port = n
	}

	q := u.Query()
	if q.Get("security") != "reality" {
		return nil, fmt.Errorf("only security=reality is supported (got %q)", q.Get("security"))
	}
	if q.Get("type") != "" && q.Get("type") != "tcp" {
		return nil, fmt.Errorf("only type=tcp is supported (got %q)", q.Get("type"))
	}

	info := &VLESSInfo{
		Server:    u.Hostname(),
		Port:      port,
		UUID:      u.User.Username(),
		PublicKey: q.Get("pbk"),
		ShortID:   q.Get("sid"),
		SNI:       q.Get("sni"),
	}
	if info.PublicKey == "" {
		return nil, fmt.Errorf("pbk (public_key) is missing in link")
	}
	if info.SNI == "" {
		return nil, fmt.Errorf("sni is missing in link")
	}
	return info, nil
}


func (v *VLESSInfo) ToConfig() Config {
	cfg := Default()
	cfg.Mode = "split"
	cfg.Server = v.Server
	cfg.Port = v.Port
	cfg.UUID = v.UUID
	cfg.PublicKey = v.PublicKey
	cfg.ShortID = v.ShortID
	cfg.SNI = v.SNI
	return cfg
}