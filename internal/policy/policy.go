package policy

import (
	"fmt"
	"strings"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
)


type Rule struct {
	Domains  []string
	Process  []string
	Outbound string
	Fragment bool
	Reason   string
}

func Rules(cfg config.Config) []Rule {
	steamDomains := []string{
		"steampowered.com",
		"steamstatic.com",
		"steamcommunity.com",
		"steamcontent.com",
		"steamusercontent.com",
	}
	steamProcesses := []string{"steam.exe", "steamwebhelper.exe"}

	outbound := "proxy"
	fragment := cfg.Mode == "fragment"

	return []Rule{
		{Domains: steamDomains, Outbound: outbound, Fragment: fragment, Reason: "steam domain"},
		{Process: steamProcesses, Outbound: outbound, Fragment: fragment, Reason: "steam process"},
	}
}


func Explain(cfg config.Config, input string) string {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return "usage: explain <domain-or-process>"
	}

	rules := Rules(cfg)
	isProcess := strings.HasSuffix(input, ".exe")

	for _, r := range rules {
		if isProcess {
			for _, p := range r.Process {
				if strings.EqualFold(p, input) {
					return formatMatch(cfg, input, r)
				}
			}
		} else {
			for _, d := range r.Domains {
				if input == d || strings.HasSuffix(input, "."+d) {
					return formatMatch(cfg, input, r)
				}
			}
		}
	}


	return fmt.Sprintf(
		"input:    %s\ntype:     %s\nmatch:    none (final rule)\noutbound: direct\nfragment: no\nreason:   no rule matched, traffic goes directly",
		input, inputType(isProcess),
	)
}

func formatMatch(cfg config.Config, input string, r Rule) string {
	frag := "no"
	if r.Fragment {
		frag = "yes (tls_fragment: true)"
	}
	return fmt.Sprintf(
		"input:    %s\ntype:     %s\nmatch:    %s\noutbound: %s\nfragment: %s\nreason:   matched %s rule",
		input, inputType(strings.HasSuffix(input, ".exe")), r.Reason, r.Outbound, frag, r.Reason,
	)
}

func inputType(isProcess bool) string {
	if isProcess {
		return "process"
	}
	return "domain"
}