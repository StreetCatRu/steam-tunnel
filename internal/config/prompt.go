package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)


func PromptInit() (Config, error) {
	sc := bufio.NewScanner(os.Stdin)

	fmt.Println("steam-tunnel init")
	fmt.Println()
	fmt.Println("Choose mode:")
	fmt.Println("  1) fragment  - no server, free, TLS fragmentation")
	fmt.Println("  2) split     - VLESS+Reality via your VPS or subscription")
	fmt.Print("> ")

	mode := readLine(sc)
	switch strings.TrimSpace(mode) {
	case "1", "fragment":
		cfg := Default()
		cfg.Mode = "fragment"
		return cfg, nil
	case "2", "split":
		return promptSplit(sc)
	case "":
		return Config{}, fmt.Errorf("no mode selected")
	default:
		return Config{}, fmt.Errorf("unknown choice %q (use 1 or 2)", mode)
	}
}


func promptSplit(sc *bufio.Scanner) (Config, error) {
	fmt.Println()
	fmt.Println("Paste a vless:// link (or press Enter to fill fields manually):")
	fmt.Print("> ")
	link := strings.TrimSpace(readLine(sc))

	if link != "" {
		info, err := ParseVLESS(link)
		if err != nil {
			return Config{}, fmt.Errorf("cannot parse vless link: %w", err)
		}
		fmt.Println()
		fmt.Println("Parsed:")
		fmt.Printf("  server:     %s\n", info.Server)
		fmt.Printf("  port:       %d\n", info.Port)
		fmt.Printf("  uuid:       %s\n", info.UUID)
		fmt.Printf("  public_key: %s\n", info.PublicKey)
		fmt.Printf("  short_id:   %s\n", info.ShortID)
		fmt.Printf("  sni:        %s\n", info.SNI)
		fmt.Print("Save this config? (y/n) > ")
		if !yes(readLine(sc)) {
			return Config{}, fmt.Errorf("aborted by user")
		}
		return info.ToConfig(), nil
	}


	cfg := Default()
	cfg.Mode = "split"

	fmt.Print("server (hostname or IP): ")
	cfg.Server = strings.TrimSpace(readLine(sc))
	if cfg.Server == "" {
		return Config{}, fmt.Errorf("server is required")
	}

	fmt.Print("port [443]: ")
	if p := strings.TrimSpace(readLine(sc)); p != "" {
		var n int
		if _, err := fmt.Sscanf(p, "%d", &n); err != nil {
			return Config{}, fmt.Errorf("invalid port %q", p)
		}
		cfg.Port = n
	}

	fmt.Print("uuid: ")
	cfg.UUID = strings.TrimSpace(readLine(sc))
	if cfg.UUID == "" {
		return Config{}, fmt.Errorf("uuid is required")
	}

	fmt.Print("public_key (pbk): ")
	cfg.PublicKey = strings.TrimSpace(readLine(sc))
	if cfg.PublicKey == "" {
		return Config{}, fmt.Errorf("public_key is required")
	}

	fmt.Print("short_id (sid, optional): ")
	cfg.ShortID = strings.TrimSpace(readLine(sc))

	fmt.Printf("sni [%s]: ", cfg.SNI)
	if s := strings.TrimSpace(readLine(sc)); s != "" {
		cfg.SNI = s
	}

	return cfg, nil
}

func readLine(sc *bufio.Scanner) string {
	if sc.Scan() {
		return sc.Text()
	}
	return ""
}

func yes(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "y" || s == "yes"
}