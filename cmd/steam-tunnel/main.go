package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "steam-tunnel",
		Short: "Split-tunnel for Steam: only Steam traffic through proxy",
	}

	rootCmd.AddCommand(initCmd())
	rootCmd.AddCommand(upCmd())
	rootCmd.AddCommand(statusCmd())
	rootCmd.AddCommand(downCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create config.toml with default settings",
		Run: func(cmd *cobra.Command, args []string) {
			if config.Exists() {
				fmt.Printf("config already exists: %s\n", config.AbsPath())
				fmt.Println("delete it manually if you want to recreate")
				return
			}
			cfg := config.Default()
			if err := config.Save(cfg); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Printf("created %s\n", config.AbsPath())
			fmt.Println("edit it to set your server address, then run: steam-tunnel up")
		},
	}
}

func upCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Start tunnel",
		Run: func(cmd *cobra.Command, args []string) {
			if !config.Exists() {
				fmt.Println("no config found, run: steam-tunnel init")
				os.Exit(1)
			}
			cfg, err := config.Load()
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Println("loaded config:")
			fmt.Printf("  server:   %s\n", cfg.Server)
			fmt.Printf("  port:     %d\n", cfg.Port)
			fmt.Printf("  protocol: %s\n", cfg.Protocol)
			fmt.Printf("  mode:     %s\n", cfg.Mode)
			fmt.Println("[up] would start tunnel (sing-box integration comes next)")
		},
	}
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show tunnel status",
		Run: func(cmd *cobra.Command, args []string) {
			if !config.Exists() {
				fmt.Println("status: no config found (run init)")
				return
			}
			cfg, err := config.Load()
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Println("status: config present, tunnel not running")
			fmt.Printf("  server:   %s\n", cfg.Server)
			fmt.Printf("  protocol: %s\n", cfg.Protocol)
			fmt.Printf("  mode:     %s\n", cfg.Mode)
		},
	}
}

func downCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Stop tunnel",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("[down] tunnel is not running (nothing to stop)")
		},
	}
}