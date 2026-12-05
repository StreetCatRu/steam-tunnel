package singbox

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
)


func BuildConfig(cfg config.Config) (map[string]any, error) {
	var proxyOutbound map[string]any
	var fragmentAction any

	switch cfg.Mode {
	case "fragment":
		proxyOutbound = map[string]any{
			"type": "direct",
			"tag":  "proxy",
		}
		fragmentAction = buildFragmentAction(cfg)
	case "split", "":
		o, err := buildRealityOutbound(cfg)
		if err != nil {
			return nil, err
		}
		proxyOutbound = o
		fragmentAction = nil
	case "cloudflare":
		o, err := buildCloudflareOutbound(cfg)
		if err != nil {
			return nil, err
		}
		proxyOutbound = o
		fragmentAction = nil
	default:
		return nil, fmt.Errorf("unknown mode %q (supported: split, fragment, cloudflare)", cfg.Mode)
	}

	direct := map[string]any{
		"type": "direct",
		"tag":  "direct",
	}

	steamRule := map[string]any{
		"domain_suffix": []string{
			"steampowered.com",
			"steamstatic.com",
			"steamcommunity.com",
			"steamcontent.com",
			"steamusercontent.com",
		},
		"outbound": "proxy",
	}
	processRule := map[string]any{
		"process_name": []string{"steam.exe", "steamwebhelper.exe"},
		"outbound":     "proxy",
	}

	if fragmentAction != nil {
		steamRule["tls_fragment"] = fragmentAction
		processRule["tls_fragment"] = fragmentAction
	}

	rules := []map[string]any{steamRule, processRule}

	return map[string]any{
		"log": map[string]any{
			"level":     "info",
			"timestamp": true,
		},
		"outbounds": []any{proxyOutbound, direct},
		"route": map[string]any{
			"rules":                 rules,
			"final":                 "direct",
			"auto_detect_interface": true,
		},
	}, nil
}


func buildRealityOutbound(cfg config.Config) (map[string]any, error) {
	if cfg.Server == "" {
		return nil, fmt.Errorf("server is empty, edit config.toml")
	}
	if cfg.UUID == "" {
		return nil, fmt.Errorf("uuid is empty, edit config.toml")
	}
	if cfg.PublicKey == "" {
		return nil, fmt.Errorf("public_key is empty, edit config.toml")
	}

	return map[string]any{
		"type":        "vless",
		"tag":         "proxy",
		"server":      cfg.Server,
		"server_port": cfg.Port,
		"uuid":        cfg.UUID,
		"tls": map[string]any{
			"enabled":     true,
			"server_name": cfg.SNI,
			"utls": map[string]any{
				"enabled":     true,
				"fingerprint": "chrome",
			},
			"reality": map[string]any{
				"enabled":    true,
				"public_key": cfg.PublicKey,
				"short_id":   cfg.ShortID,
			},
		},
	}, nil
}


func buildFragmentAction(cfg config.Config) any {
	return true
}

func buildCloudflareOutbound(cfg config.Config) (map[string]any, error) {
	if cfg.WorkerURL == "" {
		return nil, fmt.Errorf("worker_url is empty, edit config.toml")
	}

	return map[string]any{
		"type": "http",
		"tag":  "proxy",
		"server": "localhost",
		"server_port": 0,
		"path": cfg.WorkerURL,
	}, nil
}


func WriteConfig(cfg config.Config) (string, error) {
	m, err := BuildConfig(cfg)
	if err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	const path = "sing-box.json"
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}