package main

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
	"github.com/StreetCatRU/steam-tunnel/internal/errs"
	"github.com/StreetCatRU/steam-tunnel/internal/healthcheck"
	"github.com/StreetCatRU/steam-tunnel/internal/installer"
	"github.com/StreetCatRU/steam-tunnel/internal/policy"
	"github.com/StreetCatRU/steam-tunnel/internal/singbox"
	"github.com/StreetCatRU/steam-tunnel/internal/version"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "steam-tunnel",
		Short: "Split-tunnel for Steam: only Steam traffic through proxy",
		Long: `steam-tunnel routes only Steam traffic through a proxy (mode=split, needs VPS)
or applies TLS fragmentation (mode=fragment, no server required).
All other traffic goes directly.`,
	}

	rootCmd.AddCommand(initCmd())
	rootCmd.AddCommand(upCmd())
	rootCmd.AddCommand(statusCmd())
	rootCmd.AddCommand(downCmd())
	rootCmd.AddCommand(explainCmd())
	rootCmd.AddCommand(installCmd())
	rootCmd.AddCommand(uninstallCmd())
	rootCmd.AddCommand(versionCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}


func fail(err error) {
	if h, ok := err.(*errs.Hint); ok {
		fmt.Fprintln(os.Stderr, h.Format())
	} else {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	os.Exit(1)
}

func initCmd() *cobra.Command {
	var nonInteractive bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create config.toml (interactive)",
		Long: `Creates config.toml. By default runs an interactive wizard:
choose fragment (no server) or split (VLESS+Reality), then paste a
vless:// link or fill fields manually.

Use --non-interactive to write default values instead.`,
		Example: `  steam-tunnel init
  steam-tunnel init --non-interactive`,
		Run: func(cmd *cobra.Command, args []string) {
			if config.Exists() {
				fmt.Printf("config already exists: %s\n", config.AbsPath())
				fmt.Println("delete it manually if you want to recreate")
				return
			}

			var cfg config.Config
			if nonInteractive {
				cfg = config.Default()
				fmt.Println("writing default config (non-interactive)")
			} else {
				c, err := config.PromptInit()
				if err != nil {
					fail(err)
				}
				cfg = c
			}

			if err := config.Save(cfg); err != nil {
				fail(err)
			}
			fmt.Printf("created %s\n", config.AbsPath())
			fmt.Printf("mode: %s\n", cfg.Mode)
			fmt.Println("next: steam-tunnel up")
		},
	}
	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "write default config without questions")
	return cmd
}

func upCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "up",
		Short: "Start tunnel",
		Example: `  steam-tunnel up
  steam-tunnel up --dry-run   # generate sing-box.json without starting`,
		Run: func(cmd *cobra.Command, args []string) {
			if !config.Exists() {
				fail(errs.NoConfig())
			}
			cfg, err := config.Load()
			if err != nil {
				fail(err)
			}
			if singbox.IsRunning() {
				fail(errs.AlreadyRunning())
			}
			path, err := singbox.WriteConfig(cfg)
			if err != nil {
				fail(err)
			}
			fmt.Printf("generated %s\n", path)
			if dryRun {
				fmt.Println("[up] dry-run: not starting sing-box")
				return
			}
			if err := singbox.Start(path); err != nil {
				fail(err)
			}
			fmt.Println("[up] sing-box started")
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "generate config without starting sing-box")
	return cmd
}

func statusCmd() *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show tunnel status",
		Example: `  steam-tunnel status
  steam-tunnel status --check`,
		Run: func(cmd *cobra.Command, args []string) {
			if !config.Exists() {
				fail(errs.NoConfig())
			}
			cfg, err := config.Load()
			if err != nil {
				fail(err)
			}

			fmt.Printf("version:    %s\n", version.String())
			fmt.Printf("mode:       %s\n", cfg.Mode)
			fmt.Printf("config:     %s\n", config.AbsPath())

			if cfg.Mode == "split" {
				fmt.Printf("server:     %s:%d\n", cfg.Server, cfg.Port)
				fmt.Printf("protocol:   %s\n", cfg.Protocol)
			}

			if cfg.Mode == "cloudflare" {
				fmt.Printf("worker:     %s\n", cfg.WorkerURL)
			}

			running := singbox.IsRunning()
			fmt.Printf("tunnel:     %s\n", map[bool]string{true: "running", false: "stopped"}[running])

			if running {
				pid, _ := singbox.ReadPID()
				if pid > 0 {
					fmt.Printf("  pid:      %d\n", pid)
				}
				singboxBin, err := singbox.BinaryPath()
				if err == nil {
					fmt.Printf("  sing-box: %s\n", singboxBin)
				}
				singboxCfg := singbox.ConfigPath()
				fmt.Printf("  config:   %s\n", singboxCfg)
			}

			if check {
				fmt.Println()
				fmt.Println("health check:")
				if !running {
					fmt.Println("  tunnel is not running, skipping check")
					return
				}
				domains := []string{"api.steampowered.com", "store.steampowered.com"}
				for _, domain := range domains {
					r := healthcheck.Check(domain, 5*time.Second)
					fmt.Printf("  %s  %s  %v  (HTTP %d)\n",
						domain, r.Status, r.Latency, r.HTTPCode)
				}
			}
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "run health check against Steam API")
	return cmd
}

func downCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Stop tunnel",
		Example: `  steam-tunnel down`,
		Run: func(cmd *cobra.Command, args []string) {
			if err := singbox.Stop(); err != nil {
				fail(err)
			}
			fmt.Println("[down] sing-box stopped")
		},
	}
}

func explainCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "explain <domain-or-process>",
		Short: "Explain which routing rule matches a domain or process",
		Example: `  steam-tunnel explain store.steampowered.com
  steam-tunnel explain steam.exe`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if !config.Exists() {
				fail(errs.NoConfig())
			}
			cfg, err := config.Load()
			if err != nil {
				fail(err)
			}
			fmt.Println(policy.Explain(cfg, args[0]))
		},
	}
}

func installCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install steam-tunnel to LOCALAPPDATA and add to PATH",
		Long: `Installs the latest steam-tunnel.exe and sing-box.exe from GitHub
to %LOCALAPPDATA%\steam-tunnel\ and adds the directory to the user PATH.

Also creates a start menu launcher (steam-tunnel.cmd) so you can run
it from any terminal after restarting.

Requires no local files — downloads everything automatically.`,
		Example: `  steam-tunnel install`,
		Run: func(cmd *cobra.Command, args []string) {
			if installer.Installed() {
				fmt.Println("already installed, use: steam-tunnel uninstall first")
				return
			}

			if err := installer.Install(""); err != nil {
				fail(errs.SingBoxStartFailed(err))
			}
		},
	}
	return cmd
}

func uninstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove steam-tunnel from the system",
		Long: `Removes steam-tunnel.exe, sing-box.exe, and the install directory
from %LOCALAPPDATA%\steam-tunnel\. Also removes the start menu
launcher and removes the directory from user PATH.`,
		Example: `  steam-tunnel uninstall`,
		Run: func(cmd *cobra.Command, args []string) {
			if !installer.Installed() {
				fmt.Println("not installed")
				return
			}

			if err := installer.Uninstall(); err != nil {
				fail(errs.SingBoxStartFailed(err))
			}
		},
	}
	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version info",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(version.Full())
		},
	}
}