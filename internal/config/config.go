package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)


type Config struct {
	Server           string `toml:"server"`
	Port             int    `toml:"port"`
	Protocol         string `toml:"protocol"`
	Mode             string `toml:"mode"`
	UUID             string `toml:"uuid"`
	PublicKey        string `toml:"public_key"`
	ShortID          string `toml:"short_id"`
	SNI              string `toml:"sni"`
	FragmentSize     int    `toml:"fragment_size"`
	FragmentFallback int    `toml:"fragment_fallback_ms"`
	WorkerURL        string `toml:"worker_url"`
}


func Default() Config {
	return Config{
		Server:           "",
		Port:             443,
		Protocol:         "vless-reality",
		Mode:             "split",
		UUID:             "",
		PublicKey:        "",
		ShortID:          "",
		SNI:              "www.microsoft.com",
		FragmentSize:     100,
		FragmentFallback: 10,
	}
}


func Path() string {
	return "config.toml"
}


func Exists() bool {
	_, err := os.Stat(Path())
	return err == nil
}


func Save(cfg Config) error {
	p := AbsPath()
	f, err := os.Create(p)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", p, err)
	}
	defer f.Close()

	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		return fmt.Errorf("cannot encode config: %w", err)
	}
	return nil
}


func Load() (Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(Path(), &cfg); err != nil {
		return cfg, fmt.Errorf("cannot read %s: %w", Path(), err)
	}
	switch cfg.Mode {
	case "split", "fragment", "cloudflare":
	default:
		return cfg, fmt.Errorf("invalid mode %q (must be \"split\", \"fragment\", or \"cloudflare\")", cfg.Mode)
	}
	if cfg.Mode == "cloudflare" && cfg.WorkerURL == "" {
		return cfg, fmt.Errorf("cloudflare mode requires worker_url in config.toml")
	}
	return cfg, nil
}


func AbsPath() string {
	abs, err := filepath.Abs(Path())
	if err != nil {
		return Path()
	}
	return abs
}