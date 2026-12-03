package singbox

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
)

func BuildConfig(cfg config.Config) (map[string]any, error) {
	if cfg.Server == "" {
		return nil, fmt.Errorf("server is empty, edit config.toml")
	}
	if cfg.UUID == "" {
		return nil, fmt.Errorf("uuid is empty, edit config.toml")
	}
	if cfg.PublicKey == "" {
		return nil, fmt.Errorf("public_key is empty, edit config.toml")
	}

	outbound := map[string]any{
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
	}

	direct := map[string]any{
		"type": "direct",
		"tag":  "direct",
	}

	rules := []map[string]any{
		{
			"domain_suffix": []string{
				"steampowered.com",
				"steamstatic.com",
				"steamcommunity.com",
				"steamcontent.com",
				"steamusercontent.com",
			},
			"outbound": "proxy",
		},
		{
			"process_name": []string{"steam.exe", "steamwebhelper.exe"},
			"outbound":     "proxy",
		},
	}

	return map[string]any{
		"log": map[string]any{
			"level":     "info",
			"timestamp": true,
		},
		"outbounds": []any{outbound, direct},
		"route": map[string]any{
			"rules":                 rules,
			"final":                 "direct",
			"auto_detect_interface": true,
		},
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