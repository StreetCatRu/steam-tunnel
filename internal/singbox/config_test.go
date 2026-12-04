package singbox

import (
	"encoding/json"
	"testing"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
)

func TestBuildConfigFragment(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "fragment"

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig(fragment): %v", err)
	}

	// Check outbounds
	outbounds, ok := m["outbounds"].([]any)
	if !ok {
		t.Fatal("outbounds key missing or not []any")
	}
	if len(outbounds) != 2 {
		t.Fatalf("outbounds count = %d, want 2", len(outbounds))
	}

	// First outbound should be "proxy" (direct mode for fragment)
	proxy, ok := outbounds[0].(map[string]any)
	if !ok {
		t.Fatal("first outbound is not a map")
	}
	if proxy["type"] != "direct" {
		t.Errorf("proxy type = %q, want %q", proxy["type"], "direct")
	}
	if proxy["tag"] != "proxy" {
		t.Errorf("proxy tag = %q, want %q", proxy["tag"], "proxy")
	}

	// Second outbound should be "direct"
	direct, ok := outbounds[1].(map[string]any)
	if !ok {
		t.Fatal("second outbound is not a map")
	}
	if direct["tag"] != "direct" {
		t.Errorf("direct tag = %q, want %q", direct["tag"], "direct")
	}

	// Check rules
	route := m["route"].(map[string]any)
	rules := route["rules"].([]map[string]any)
	if len(rules) != 2 {
		t.Fatalf("rules count = %d, want 2", len(rules))
	}

	// Each rule should have tls_fragment: true
	for i, rule := range rules {
		if _, ok := rule["tls_fragment"]; !ok {
			t.Errorf("rule %d missing tls_fragment", i)
		}
	}
}

func TestBuildConfigSplit(t *testing.T) {
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Protocol:  "vless-reality",
		Mode:      "split",
		UUID:      "test-uuid",
		PublicKey: "test-pbk",
		SNI:       "cdn.example.com",
		ShortID:   "abc",
	}

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig(split): %v", err)
	}

	outbounds := m["outbounds"].([]any)
	proxy := outbounds[0].(map[string]any)

	if proxy["type"] != "vless" {
		t.Errorf("proxy type = %q, want %q", proxy["type"], "vless")
	}
	if proxy["server"] != "my.vps.com" {
		t.Errorf("proxy server = %q, want %q", proxy["server"], "my.vps.com")
	}
	if proxy["server_port"] != 443 {
		t.Errorf("proxy server_port = %v, want 443", proxy["server_port"])
	}
	if proxy["uuid"] != "test-uuid" {
		t.Errorf("proxy uuid = %q, want %q", proxy["uuid"], "test-uuid")
	}

	tls := proxy["tls"].(map[string]any)
	if !tls["enabled"].(bool) {
		t.Error("tls.enabled should be true")
	}
	if tls["server_name"] != "cdn.example.com" {
		t.Errorf("tls.server_name = %q, want %q", tls["server_name"], "cdn.example.com")
	}

	reality := tls["reality"].(map[string]any)
	if !reality["enabled"].(bool) {
		t.Error("reality.enabled should be true")
	}
	if reality["public_key"] != "test-pbk" {
		t.Errorf("reality.public_key = %q, want %q", reality["public_key"], "test-pbk")
	}
}

func TestBuildConfigSplitMissingServer(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "split"
	// Server is empty

	_, err := BuildConfig(cfg)
	if err == nil {
		t.Error("BuildConfig(split, empty server) should error")
	}
}

func TestBuildConfigSplitMissingUUID(t *testing.T) {
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Mode:      "split",
		UUID:      "", // empty
		PublicKey: "test-pbk",
		SNI:       "cdn.example.com",
	}

	_, err := BuildConfig(cfg)
	if err == nil {
		t.Error("BuildConfig(split, empty uuid) should error")
	}
}

func TestBuildConfigSplitMissingPublicKey(t *testing.T) {
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Mode:      "split",
		UUID:      "test-uuid",
		PublicKey: "", // empty
		SNI:       "cdn.example.com",
	}

	_, err := BuildConfig(cfg)
	if err == nil {
		t.Error("BuildConfig(split, empty public_key) should error")
	}
}

func TestBuildConfigUnknownMode(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "unknown"

	_, err := BuildConfig(cfg)
	if err == nil {
		t.Error("BuildConfig(unknown mode) should error")
	}
}

func TestBuildConfigDomainRules(t *testing.T) {
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Mode:      "split",
		UUID:      "test-uuid",
		PublicKey: "test-pbk",
		SNI:       "cdn.example.com",
	}

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig: %v", err)
	}

	route := m["route"].(map[string]any)
	rules := route["rules"].([]map[string]any)

	domainRule := rules[0]
	domains := domainRule["domain_suffix"].([]string)
	expected := []string{
		"steampowered.com",
		"steamstatic.com",
		"steamcommunity.com",
		"steamcontent.com",
		"steamusercontent.com",
	}
	if len(domains) != len(expected) {
		t.Fatalf("domains count = %d, want %d", len(domains), len(expected))
	}
	for i, d := range expected {
		if domains[i] != d {
			t.Errorf("domain[%d] = %q, want %q", i, domains[i], d)
		}
	}
}

func TestBuildConfigProcessRules(t *testing.T) {
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Mode:      "split",
		UUID:      "test-uuid",
		PublicKey: "test-pbk",
		SNI:       "cdn.example.com",
	}

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig: %v", err)
	}

	route := m["route"].(map[string]any)
	rules := route["rules"].([]map[string]any)

	procRule := rules[1]
	procs := procRule["process_name"].([]string)
	if len(procs) != 2 {
		t.Fatalf("processes count = %d, want 2", len(procs))
	}
	if procs[0] != "steam.exe" {
		t.Errorf("process[0] = %q, want %q", procs[0], "steam.exe")
	}
	if procs[1] != "steamwebhelper.exe" {
		t.Errorf("process[1] = %q, want %q", procs[1], "steamwebhelper.exe")
	}
}

func TestBuildConfigLog(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "fragment"

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig: %v", err)
	}

	log := m["log"].(map[string]any)
	if log["level"] != "info" {
		t.Errorf("log.level = %q, want %q", log["level"], "info")
	}
	if !log["timestamp"].(bool) {
		t.Error("log.timestamp should be true")
	}
}

func TestBuildConfigAutoDetectInterface(t *testing.T) {
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Mode:      "split",
		UUID:      "test-uuid",
		PublicKey: "test-pbk",
		SNI:       "cdn.example.com",
	}

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig: %v", err)
	}

	route := m["route"].(map[string]any)
	if !route["auto_detect_interface"].(bool) {
		t.Error("route.auto_detect_interface should be true")
	}
}

func TestBuildConfigJSONMarshal(t *testing.T) {
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Mode:      "split",
		UUID:      "test-uuid",
		PublicKey: "test-pbk",
		SNI:       "cdn.example.com",
	}

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig: %v", err)
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if len(data) == 0 {
		t.Error("json.Marshal returned empty data")
	}

	// Verify it's valid JSON
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal roundtrip: %v", err)
	}
}

func TestBuildConfigDefaultMode(t *testing.T) {
	// Empty mode should be treated as "split"
	cfg := config.Config{
		Server:    "my.vps.com",
		Port:      443,
		Mode:      "", // empty, should default to split behavior
		UUID:      "test-uuid",
		PublicKey: "test-pbk",
		SNI:       "cdn.example.com",
	}

	m, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig(empty mode) should work: %v", err)
	}

	// Verify it built a vless outbound (split mode behavior)
	outbounds := m["outbounds"].([]any)
	proxy := outbounds[0].(map[string]any)
	if proxy["type"] != "vless" {
		t.Errorf("empty mode should build vless outbound, got %q", proxy["type"])
	}
}
