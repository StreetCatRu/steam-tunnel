package singbox

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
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

	"github.com/StreetCatRU/steam-tunnel/internal/errs"
)

const releaseAPI = "https://api.github.com/repos/SagerNet/sing-box/releases/latest"

type ghRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// EnsureBinary returns the path to sing-box: first looks next to
// steam-tunnel.exe and in PATH, then in the cache, then downloads from GitHub.
func EnsureBinary() (string, error) {
	if p, err := findLocal(); err == nil {
		return p, nil
	}
	cacheDir, err := cachePath()
	if err != nil {
		return "", err
	}
	bin := filepath.Join(cacheDir, binaryName())
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("cannot create cache dir: %w", err)
	}
	if err := downloadLatest(cacheDir); err != nil {
		return "", errs.DownloadFailed(err)
	}
	if _, err := os.Stat(bin); err != nil {
		return "", fmt.Errorf("sing-box not found after download: %w", err)
	}
	return bin, nil
}

// findLocal looks for sing-box next to the executable and in PATH.
func findLocal() (string, error) {
	name := binaryName()
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("not found locally")
}

func cachePath() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "steam-tunnel"), nil
}

func binaryName() string {
	if runtime.GOOS == "windows" {
		return "sing-box.exe"
	}
	return "sing-box"
}

func downloadLatest(dir string) error {
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(releaseAPI)
	if err != nil {
		return fmt.Errorf("cannot query GitHub: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return fmt.Errorf("cannot parse GitHub release: %w", err)
	}

	want := fmt.Sprintf("%s-%s", runtime.GOOS, runtime.GOARCH)
	var assetURL, assetName, assetDigest string
	for _, a := range rel.Assets {
		if strings.Contains(a.Name, want) && strings.HasSuffix(a.Name, ".zip") {
			assetURL = a.URL
			assetName = a.Name
			assetDigest = a.Digest
			break
		}
	}
	if assetURL == "" {
		return fmt.Errorf("no sing-box asset for %s/%s in release %s", runtime.GOOS, runtime.GOARCH, rel.TagName)
	}

	zipPath := filepath.Join(dir, "sing-box.zip")
	if err := downloadFile(client, assetURL, zipPath); err != nil {
		return fmt.Errorf("cannot download %s: %w", assetName, err)
	}
	defer os.Remove(zipPath)

	if assetDigest != "" {
		if err := verifyChecksum(zipPath, assetDigest); err != nil {
			return fmt.Errorf("checksum mismatch: %w", err)
		}
	}

	if err := unzipBinary(zipPath, dir, binaryName()); err != nil {
		return fmt.Errorf("cannot unzip %s: %w", assetName, err)
	}
	return nil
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
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	return err
}

func verifyChecksum(path, digest string) error {
	parts := strings.SplitN(digest, ":", 2)
	if len(parts) != 2 || parts[0] != "sha256" {
		return fmt.Errorf("unsupported digest format %q", digest)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, parts[1]) {
		return fmt.Errorf("expected %s, got %s", parts[1], got)
	}
	return nil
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