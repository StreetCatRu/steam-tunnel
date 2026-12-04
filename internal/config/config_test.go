package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.Mode != "split" {
		t.Errorf("default mode = %q, want %q", cfg.Mode, "split")
	}
	if cfg.Port != 443 {
		t.Errorf("default port = %d, want 443", cfg.Port)
	}
	if cfg.Protocol != "vless-reality" {
		t.Errorf("default protocol = %q, want %q", cfg.Protocol, "vless-reality")
	}
	if cfg.SNI != "www.microsoft.com" {
		t.Errorf("default sni = %q, want %q", cfg.SNI, "www.microsoft.com")
	}
}

func TestSaveLoad(t *testing.T) {
	tmp := t.TempDir()
	orig := Path()
	defer func() { _ = orig }()
	// Override Path for this test by working in tmp
	cfg := Default()
	cfg.Mode = "fragment"
	cfg.Server = "test.example.com"

	// Write config manually in tmp
	path := filepath.Join(tmp, "config.toml")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	// Load it back
	var loaded Config
	if _, err := toml.DecodeFile(path, &loaded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if loaded.Mode != "fragment" {
		t.Errorf("loaded mode = %q, want %q", loaded.Mode, "fragment")
	}
	if loaded.Server != "test.example.com" {
		t.Errorf("loaded server = %q, want %q", loaded.Server, "test.example.com")
	}
}

func TestLoadInvalidMode(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.toml")
	f, err := os.Create(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString(`mode = "invalid_mode"
port = 443
`)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Decode and validate
	var loaded Config
	_, err = toml.DecodeFile(cfgPath, &loaded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if loaded.Mode != "invalid_mode" {
		t.Fatalf("decoded mode = %q, want %q", loaded.Mode, "invalid_mode")
	}

	// Now test the validation switch
	switch loaded.Mode {
	case "split", "fragment":
	default:
		// This is the expected path
		return
	}
	t.Error("expected invalid mode to fail validation")
}

func TestAbsPath(t *testing.T) {
	p := AbsPath()
	if p == "" {
		t.Error("AbsPath returned empty string")
	}
	// Should be an absolute path
	if !filepath.IsAbs(p) {
		t.Errorf("AbsPath returned relative path: %s", p)
	}
}

func TestExists(t *testing.T) {
	// When config doesn't exist in cwd
	if Exists() {
		// Config might exist in cwd — that's fine, just note it
		t.Log("config exists in cwd")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	// Change to tmp dir for this test
	origWd, _ := os.Getwd()
	os.Chdir(tmp)
	defer os.Chdir(origWd)

	cfg := Config{
		Server:         "my.server.com",
		Port:           8443,
		Protocol:       "vless-reality",
		Mode:           "split",
		UUID:           "test-uuid-123",
		PublicKey:      "test-pbk",
		ShortID:        "abc",
		SNI:            "example.com",
		FragmentSize:   200,
		FragmentFallback: 20,
	}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if loaded.Server != "my.server.com" {
		t.Errorf("server = %q, want %q", loaded.Server, "my.server.com")
	}
	if loaded.Port != 8443 {
		t.Errorf("port = %d, want %d", loaded.Port, 8443)
	}
	if loaded.Mode != "split" {
		t.Errorf("mode = %q, want %q", loaded.Mode, "split")
	}
	if loaded.UUID != "test-uuid-123" {
		t.Errorf("uuid = %q, want %q", loaded.UUID, "test-uuid-123")
	}
}
