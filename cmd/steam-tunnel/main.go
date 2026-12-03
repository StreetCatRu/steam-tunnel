package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/StreetCatRU/steam-tunnel/internal/config"
	"github.com/StreetCatRU/steam-tunnel/internal/singbox"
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
			if singbox.IsRunning() {
				fmt.Println("tunnel already running, use 'down' first")
				return
			}
			path, err := singbox.WriteConfig(cfg)
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Printf("generated %s\n", path)
			if err := singbox.Start(path); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Println("[up] sing-box started")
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
			cfg, _ := config.Load()
			running := singbox.IsRunning()
			fmt.Printf("tunnel running: %v\n", running)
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
			if err := singbox.Stop(); err != nil {
				fmt.Println("[down]", err)
				return
			}
			fmt.Println("[down] sing-box stopped")
		},
	}
}