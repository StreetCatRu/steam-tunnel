package policy

import (
	"strings"
	"testing"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
)

func TestRules(t *testing.T) {
	tests := []struct {
		name          string
		mode          string
		wantOutbound  string
		wantFragment  bool
		wantDomainCnt int
		wantProcCnt   int
	}{
		{
			name:          "fragment mode",
			mode:          "fragment",
			wantOutbound:  "proxy",
			wantFragment:  true,
			wantDomainCnt: 5,
			wantProcCnt:   2,
		},
		{
			name:          "split mode",
			mode:          "split",
			wantOutbound:  "proxy",
			wantFragment:  false,
			wantDomainCnt: 5,
			wantProcCnt:   2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Default()
			cfg.Mode = tt.mode
			rules := Rules(cfg)

			if len(rules) != 2 {
				t.Errorf("got %d rules, want 2", len(rules))
			}

			// Domain rule
			domainRule := rules[0]
			if domainRule.Outbound != tt.wantOutbound {
				t.Errorf("domain rule outbound = %q, want %q", domainRule.Outbound, tt.wantOutbound)
			}
			if domainRule.Fragment != tt.wantFragment {
				t.Errorf("domain rule fragment = %v, want %v", domainRule.Fragment, tt.wantFragment)
			}
			if len(domainRule.Domains) != tt.wantDomainCnt {
				t.Errorf("domain rule domains count = %d, want %d", len(domainRule.Domains), tt.wantDomainCnt)
			}
			if domainRule.Reason != "steam domain" {
				t.Errorf("domain rule reason = %q, want %q", domainRule.Reason, "steam domain")
			}

			// Process rule
			procRule := rules[1]
			if procRule.Outbound != tt.wantOutbound {
				t.Errorf("process rule outbound = %q, want %q", procRule.Outbound, tt.wantOutbound)
			}
			if procRule.Fragment != tt.wantFragment {
				t.Errorf("process rule fragment = %v, want %v", procRule.Fragment, tt.wantFragment)
			}
			if len(procRule.Process) != tt.wantProcCnt {
				t.Errorf("process rule process count = %d, want %d", len(procRule.Process), tt.wantProcCnt)
			}
		})
	}
}

func TestExplainDomainMatch(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "fragment"

	tests := []struct {
		input       string
		wantMatch   string
		wantOutbound string
		wantFragment string
	}{
		{"store.steampowered.com", "steam domain", "proxy", "yes (tls_fragment: true)"},
		{"steampowered.com", "steam domain", "proxy", "yes (tls_fragment: true)"},
		{"cdn.steamstatic.com", "steam domain", "proxy", "yes (tls_fragment: true)"},
		{"steamcommunity.com", "steam domain", "proxy", "yes (tls_fragment: true)"},
		{"steamcontent.com", "steam domain", "proxy", "yes (tls_fragment: true)"},
		{"steamusercontent.com", "steam domain", "proxy", "yes (tls_fragment: true)"},
		{"sub.steampowered.com", "steam domain", "proxy", "yes (tls_fragment: true)"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Explain(cfg, tt.input)
			if !strings.Contains(result, "match:    "+tt.wantMatch) {
				t.Errorf("Explain(%q) missing %q in match line\n%s", tt.input, tt.wantMatch, result)
			}
			if !strings.Contains(result, "outbound: "+tt.wantOutbound) {
				t.Errorf("Explain(%q) missing %q in outbound line\n%s", tt.input, tt.wantOutbound, result)
			}
			if !strings.Contains(result, "fragment: "+tt.wantFragment) {
				t.Errorf("Explain(%q) missing %q in fragment line\n%s", tt.input, tt.wantFragment, result)
			}
		})
	}
}

func TestExplainProcessMatch(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "fragment"

	tests := []string{"steam.exe", "steamwebhelper.exe"}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			result := Explain(cfg, input)
			if !strings.Contains(result, "type:     process") {
				t.Errorf("Explain(%q) should show type=process\n%s", input, result)
			}
			if !strings.Contains(result, "match:    steam process") {
				t.Errorf("Explain(%q) should match steam process rule\n%s", input, result)
			}
		})
	}
}

func TestExplainNoMatch(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "fragment"

	result := Explain(cfg, "example.com")
	if !strings.Contains(result, "match:    none (final rule)") {
		t.Errorf("Explain(%q) should show no match\n%s", "example.com", result)
	}
	if !strings.Contains(result, "outbound: direct") {
		t.Errorf("Explain(%q) should show direct outbound\n%s", "example.com", result)
	}
	if !strings.Contains(result, "fragment: no") {
		t.Errorf("Explain(%q) should show fragment=no\n%s", "example.com", result)
	}
}

func TestExplainSplitMode(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "split"

	result := Explain(cfg, "store.steampowered.com")
	if !strings.Contains(result, "fragment: no") {
		t.Errorf("split mode should show fragment=no\n%s", result)
	}
	if !strings.Contains(result, "outbound: proxy") {
		t.Errorf("split mode should show outbound=proxy\n%s", result)
	}
}

func TestExplainEmptyInput(t *testing.T) {
	cfg := config.Default()
	result := Explain(cfg, "")
	if !strings.Contains(result, "usage:") {
		t.Errorf("empty input should show usage\n%s", result)
	}
}

func TestExplainCaseInsensitive(t *testing.T) {
	cfg := config.Default()
	cfg.Mode = "fragment"

	// Domain matching should be case insensitive
	result := Explain(cfg, "STORE.STEAMPOWERED.COM")
	if !strings.Contains(result, "match:    steam domain") {
		t.Errorf("domain match should be case insensitive\n%s", result)
	}

	// Process matching should be case insensitive
	result = Explain(cfg, "STEAM.EXE")
	if !strings.Contains(result, "match:    steam process") {
		t.Errorf("process match should be case insensitive\n%s", result)
	}
}
