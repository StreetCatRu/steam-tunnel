package installer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallDir(t *testing.T) {
	// Set LOCALAPPDATA for test
	t.Setenv("LOCALAPPDATA", "C:\\TestAppData")

	dir, err := InstallDir()
	if err != nil {
		t.Fatalf("InstallDir() error = %v", err)
	}

	want := "C:\\TestAppData\\steam-tunnel"
	if dir != want {
		t.Errorf("InstallDir() = %q, want %q", dir, want)
	}
}

func TestInstallDirMissingEnv(t *testing.T) {
	// Unset LOCALAPPDATA
	orig := os.Getenv("LOCALAPPDATA")
	os.Unsetenv("LOCALAPPDATA")
	defer os.Setenv("LOCALAPPDATA", orig)

	_, err := InstallDir()
	if err == nil {
		t.Error("InstallDir() without LOCALAPPDATA should error")
	}
}

func TestInstalled(t *testing.T) {
	// Temporarily override LOCALAPPDATA
	t.Setenv("LOCALAPPDATA", t.TempDir())

	// Should not be installed initially
	if Installed() {
		t.Error("should not be installed initially")
	}

	// Create the binary to simulate installation
	installDir, _ := InstallDir()
	binary := filepath.Join(installDir, binaryName)
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte{}, 0o755); err != nil {
		t.Fatal(err)
	}

	if !Installed() {
		t.Error("should be installed after creating binary")
	}
}

func TestRemoveFromList(t *testing.T) {
	tests := []struct {
		list   string
		item   string
		want   string
	}{
		{"C:\\a;C:\\b;C:\\c", "C:\\b", "C:\\a;C:\\c"},
		{"C:\\a;C:\\b", "C:\\c", "C:\\a;C:\\b"},
		{"C:\\a", "C:\\a", ""},
		{"C:\\a;C:\\b", "C:\\a", "C:\\b"},
		{"C:\\a;C:\\b", "C:\\b", "C:\\a"},
		{"", "C:\\a", ""},
	}

	for _, tt := range tests {
		got := removeFromList(tt.list, tt.item)
		if got != tt.want {
			t.Errorf("removeFromList(%q, %q) = %q, want %q", tt.list, tt.item, got, tt.want)
		}
	}
}

func TestCopyFile(t *testing.T) {
	tmp := t.TempDir()

	src := filepath.Join(tmp, "src.txt")
	if err := os.WriteFile(src, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	dst := filepath.Join(tmp, "dst.txt")
	if err := copyFile(src, dst); err != nil {
		t.Fatalf("copyFile() error = %v", err)
	}

	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Errorf("copied content = %q, want %q", string(data), "hello")
	}
}

func TestCopyFileSourceNotFound(t *testing.T) {
	tmp := t.TempDir()
	err := copyFile(filepath.Join(tmp, "nonexistent"), filepath.Join(tmp, "dst"))
	if err == nil {
		t.Error("copyFile() with missing source should error")
	}
}
