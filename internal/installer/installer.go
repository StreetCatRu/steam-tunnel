package installer

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	packageName  = "steam-tunnel"
	binaryName   = "steam-tunnel.exe"
	binaryNameSrc = "steam-tunnel-windows-amd64.exe"
	singBoxName  = "sing-box.exe"
	singBoxNameSrc = "sing-box-windows-amd64.zip"
	releaseAPI   = "https://api.github.com/repos/StreetCatRU/steam-tunnel/releases/latest"
	singBoxAPI   = "https://api.github.com/repos/SagerNet/sing-box/releases/latest"
)

// InstallDir returns the Windows installation directory.
func InstallDir() (string, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return "", fmt.Errorf("LOCALAPPDATA environment variable not set")
	}
	return filepath.Join(localAppData, packageName), nil
}

// Install installs steam-tunnel and sing-box to LOCALAPPDATA\steam-tunnel
// and adds the directory to the user PATH.
//
// If srcDir is non-empty, it tries to copy steam-tunnel.exe from there first.
// If not found, it downloads the latest release from GitHub.
func Install(srcDir string) error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("install is only supported on Windows")
	}

	installDir, err := InstallDir()
	if err != nil {
		return err
	}

	// Create install directory
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return fmt.Errorf("cannot create install directory: %w", err)
	}

	// Try to get steam-tunnel.exe: first from srcDir, then from GitHub
	dstBinary := filepath.Join(installDir, binaryName)
	if srcDir != "" {
		srcBinary := filepath.Join(srcDir, binaryName)
		if _, err := os.Stat(srcBinary); err == nil {
			fmt.Printf("copying %s ...\n", binaryName)
			if err := copyFile(srcBinary, dstBinary); err != nil {
				return fmt.Errorf("cannot install %s: %w", binaryName, err)
			}
		} else {
			fmt.Printf("downloading %s ...\n", binaryName)
			if err := downloadSteamTunnel(installDir); err != nil {
				return fmt.Errorf("cannot download %s: %w", binaryName, err)
			}
		}
	} else {
		fmt.Printf("downloading %s ...\n", binaryName)
		if err := downloadSteamTunnel(installDir); err != nil {
			return fmt.Errorf("cannot download %s: %w", binaryName, err)
		}
	}

	// Install sing-box.exe
	singBoxDst := filepath.Join(installDir, singBoxName)
	if srcDir != "" {
		singBoxSrc := filepath.Join(srcDir, singBoxName)
		if _, err := os.Stat(singBoxSrc); err == nil {
			fmt.Printf("copying %s ...\n", singBoxName)
			if err := copyFile(singBoxSrc, singBoxDst); err != nil {
				return fmt.Errorf("cannot install %s: %w", singBoxName, err)
			}
		} else {
			fmt.Printf("downloading %s ...\n", singBoxName)
			if err := downloadSingBox(installDir); err != nil {
				return fmt.Errorf("cannot download %s: %w", singBoxName, err)
			}
		}
	} else {
		fmt.Printf("downloading %s ...\n", singBoxName)
		if err := downloadSingBox(installDir); err != nil {
			return fmt.Errorf("cannot download %s: %w", singBoxName, err)
		}
	}

	// Add to user PATH (registry)
	if err := addToPath(installDir); err != nil {
		// Non-fatal: continue so the user can still use it
		fmt.Printf("note: could not update PATH: %v\n", err)
		fmt.Println("you can still run it from:", installDir)
	} else {
		fmt.Println("added to user PATH")
	}

	// Create start menu shortcut
	if err := createShortcut(); err != nil {
		fmt.Printf("note: could not create start menu shortcut: %v\n", err)
	}

	fmt.Printf("installed to %s\n", installDir)
	fmt.Println("next: steam-tunnel init")
	fmt.Println("      steam-tunnel up")
	fmt.Println()
	fmt.Println("restart your terminal for PATH changes to take effect")

	return nil
}

// Uninstall removes steam-tunnel from the system.
func Uninstall() error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("uninstall is only supported on Windows")
	}

	installDir, err := InstallDir()
	if err != nil {
		return err
	}

	if _, err := os.Stat(installDir); os.IsNotExist(err) {
		return fmt.Errorf("%s is not installed", installDir)
	}

	// Remove from user PATH
	if err := removeFromPath(installDir); err != nil {
		fmt.Printf("note: could not update PATH: %v\n", err)
	}

	// Remove start menu shortcut
	if err := removeShortcut(); err != nil {
		fmt.Printf("note: could not remove start menu shortcut: %v\n", err)
	}

	// Remove install directory
	if err := os.RemoveAll(installDir); err != nil {
		return fmt.Errorf("cannot remove install directory: %w", err)
	}

	fmt.Printf("uninstalled %s\n", installDir)
	return nil
}

// Installed checks whether steam-tunnel is already installed.
func Installed() bool {
	dir, err := InstallDir()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, binaryName))
	return err == nil
}

// --- internal helpers ---

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Chmod(0o755)
}

func downloadSingBox(dir string) error {
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Get(singBoxAPI)
	if err != nil {
		return fmt.Errorf("cannot query GitHub: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	var rel struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return fmt.Errorf("cannot parse GitHub release: %w", err)
	}

	want := fmt.Sprintf("%s-%s", runtime.GOOS, runtime.GOARCH)
	var assetURL string
	for _, a := range rel.Assets {
		if strings.Contains(a.Name, want) && strings.HasSuffix(a.Name, ".zip") {
			assetURL = a.URL
			break
		}
	}
	if assetURL == "" {
		return fmt.Errorf("no sing-box asset for %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	zipPath := filepath.Join(dir, "sing-box.zip")
	if err := downloadFile(client, assetURL, zipPath); err != nil {
		return fmt.Errorf("cannot download sing-box: %w", err)
	}
	defer os.Remove(zipPath)

	if err := unzipBinary(zipPath, dir, singBoxName); err != nil {
		return fmt.Errorf("cannot unzip sing-box: %w", err)
	}
	return nil
}

func downloadSteamTunnel(dir string) error {
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Get(releaseAPI)
	if err != nil {
		return fmt.Errorf("cannot query GitHub: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	var rel struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return fmt.Errorf("cannot parse GitHub release: %w", err)
	}

	var assetURL string
	for _, a := range rel.Assets {
		if a.Name == binaryNameSrc {
			assetURL = a.URL
			break
		}
	}
	if assetURL == "" {
		return fmt.Errorf("asset %s not found in release", binaryNameSrc)
	}

	dst := filepath.Join(dir, binaryName)
	return downloadFile(client, assetURL, dst)
}

func downloadFile(client *http.Client, url, dst string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %s", resp.Status)
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func unzipBinary(zipPath, dstDir, wantName string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		if filepath.Base(f.Name) == wantName {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()

			dst := filepath.Join(dstDir, wantName)
			out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return err
			}
			defer out.Close()

			_, err = io.Copy(out, rc)
			return err
		}
	}
	return fmt.Errorf("%s not found in zip", wantName)
}

// addToPath adds dir to the user PATH environment variable via the registry.
func addToPath(dir string) error {
	// Read current user PATH
	pathCmd := exec.Command("cmd", "/c", "echo", "%PATH%")
	out, err := pathCmd.Output()
	if err != nil {
		return fmt.Errorf("cannot read PATH: %w", err)
	}

	currentPath := string(out)
	currentPath = strings.TrimSpace(currentPath)

	// Check if already in PATH
	if strings.Contains(currentPath, dir) {
		return nil // already installed
	}

	// Write to registry (HKCU) — no admin required
	newPath := currentPath + `;` + dir

	regCmd := exec.Command("reg", "add", "HKCU\\Environment", "/v", "PATH", "/t", "REG_EXPAND_SZ", "/d", newPath, "/f")
	if err := regCmd.Run(); err != nil {
		// Fallback: try REG_SZ
		regCmd = exec.Command("reg", "add", "HKCU\\Environment", "/v", "PATH", "/t", "REG_SZ", "/d", newPath, "/f")
		if err := regCmd.Run(); err != nil {
			return fmt.Errorf("reg add failed: %w", err)
		}
	}

	return nil
}

// removeFromPath removes dir from the user PATH.
func removeFromPath(dir string) error {
	pathCmd := exec.Command("cmd", "/c", "echo", "%PATH%")
	out, err := pathCmd.Output()
	if err != nil {
		return err
	}

	currentPath := string(out)
	currentPath = strings.TrimSpace(currentPath)

	// Remove the directory from PATH
	newPath := removeFromList(currentPath, dir)

	if newPath == currentPath {
		return nil // not found
	}

	regCmd := exec.Command("reg", "add", "HKCU\\Environment", "/v", "PATH", "/t", "REG_EXPAND_SZ", "/d", newPath, "/f")
	if err := regCmd.Run(); err != nil {
		regCmd = exec.Command("reg", "add", "HKCU\\Environment", "/v", "PATH", "/t", "REG_SZ", "/d", newPath, "/f")
		if err := regCmd.Run(); err != nil {
			return fmt.Errorf("reg add failed: %w", err)
		}
	}

	return nil
}

func removeFromList(list, item string) string {
	parts := strings.Split(list, ";")
	var result []string
	for _, p := range parts {
		if strings.TrimSpace(p) != item {
			result = append(result, p)
		}
	}
	return strings.Join(result, ";")
}

// createShortcut creates a Start Menu entry for steam-tunnel.
func createShortcut() error {
	startMenu := os.Getenv("APPDATA")
	if startMenu == "" {
		return fmt.Errorf("APPDATA not set")
	}

	programMenu := filepath.Join(startMenu, "Microsoft", "Windows", "Start Menu", "Programs")
	shortcutDir := filepath.Join(programMenu, packageName)

	if err := os.MkdirAll(shortcutDir, 0o755); err != nil {
		return err
	}

	// Create a .bat launcher (simpler than .lnk which requires COM)
	installDir, err := InstallDir()
	if err != nil {
		return err
	}

	batPath := filepath.Join(shortcutDir, "steam-tunnel.cmd")
	content := fmt.Sprintf(`@echo off
cd /d "%s"
call steam-tunnel.exe %%*
`, installDir)

	return os.WriteFile(batPath, []byte(content), 0o644)
}

// removeShortcut removes the Start Menu entry.
func removeShortcut() error {
	startMenu := os.Getenv("APPDATA")
	if startMenu == "" {
		return nil
	}

	programMenu := filepath.Join(startMenu, "Microsoft", "Windows", "Start Menu", "Programs", packageName)
	return os.RemoveAll(programMenu)
}
