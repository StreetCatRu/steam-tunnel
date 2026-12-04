package config

import (
	"testing"
)

func TestParseVLESS(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		check   func(*testing.T, *VLESSInfo)
	}{
		{
			name:  "valid vless reality",
			input: "vless://uuid123@server.example.com:443?security=reality&type=tcp&pbk=test-pbk&sid=abc&sni=example.com",
			check: func(t *testing.T, info *VLESSInfo) {
				if info.Server != "server.example.com" {
					t.Errorf("server = %q, want %q", info.Server, "server.example.com")
				}
				if info.Port != 443 {
					t.Errorf("port = %d, want 443", info.Port)
				}
				if info.UUID != "uuid123" {
					t.Errorf("uuid = %q, want %q", info.UUID, "uuid123")
				}
				if info.PublicKey != "test-pbk" {
					t.Errorf("public_key = %q, want %q", info.PublicKey, "test-pbk")
				}
				if info.ShortID != "abc" {
					t.Errorf("short_id = %q, want %q", info.ShortID, "abc")
				}
				if info.SNI != "example.com" {
					t.Errorf("sni = %q, want %q", info.SNI, "example.com")
				}
			},
		},
		{
			name:    "empty link",
			input:   "",
			wantErr: true,
		},
		{
			name:    "not vless protocol",
			input:   "http://example.com",
			wantErr: true,
		},
		{
			name:    "missing security=reality",
			input:   "vless://uuid@server.com:443?security=tls",
			wantErr: true,
		},
		{
			name:    "unsupported type",
			input:   "vless://uuid@server.com:443?security=reality&type=udp",
			wantErr: true,
		},
		{
			name:    "missing pbk",
			input:   "vless://uuid@server.com:443?security=reality&type=tcp&sni=example.com",
			wantErr: true,
		},
		{
			name:    "missing sni",
			input:   "vless://uuid@server.com:443?security=reality&type=tcp&pbk=test-pbk",
			wantErr: true,
		},
		{
			name:    "custom port",
			input:   "vless://uuid@server.com:8443?security=reality&type=tcp&pbk=test-pbk&sni=example.com",
			wantErr: false,
			check: func(t *testing.T, info *VLESSInfo) {
				if info.Port != 8443 {
					t.Errorf("port = %d, want 8443", info.Port)
				}
			},
		},
		{
			name:    "tcp type is allowed",
			input:   "vless://uuid@server.com:443?security=reality&type=tcp&pbk=test-pbk&sni=example.com",
			wantErr: false,
		},
		{
			name:    "no type param is allowed",
			input:   "vless://uuid@server.com:443?security=reality&pbk=test-pbk&sni=example.com",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := ParseVLESS(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t, info)
			}
		})
	}
}

func TestVLESSInfoToConfig(t *testing.T) {
	info := &VLESSInfo{
		Server:    "my.vps.com",
		Port:      443,
		UUID:      "test-uuid",
		PublicKey: "test-pbk",
		ShortID:   "xyz",
		SNI:       "cdn.example.com",
	}

	cfg := info.ToConfig()

	if cfg.Mode != "split" {
		t.Errorf("mode = %q, want %q", cfg.Mode, "split")
	}
	if cfg.Server != "my.vps.com" {
		t.Errorf("server = %q, want %q", cfg.Server, "my.vps.com")
	}
	if cfg.UUID != "test-uuid" {
		t.Errorf("uuid = %q, want %q", cfg.UUID, "test-uuid")
	}
	if cfg.PublicKey != "test-pbk" {
		t.Errorf("public_key = %q, want %q", cfg.PublicKey, "test-pbk")
	}
	if cfg.ShortID != "xyz" {
		t.Errorf("short_id = %q, want %q", cfg.ShortID, "xyz")
	}
	if cfg.SNI != "cdn.example.com" {
		t.Errorf("sni = %q, want %q", cfg.SNI, "cdn.example.com")
	}
}
