package singbox

import (
	"fmt"
	"os"
	"os/exec"
)

const pidFile = "sing-box.pid"

// Start запускает sing-box.exe с указанным конфигом.
func Start(configPath string) error {
	cmd := exec.Command(".\\sing-box.exe", "run", "-c", configPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cannot start sing-box: %w", err)
	}
	if err := os.WriteFile(pidFile, []byte(fmt.Sprintf("%d", cmd.Process.Pid)), 0o644); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Stop останавливает sing-box по PID из файла.
func Stop() error {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return fmt.Errorf("sing-box is not running (no pid file)")
	}
	var pid int
	if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
		return fmt.Errorf("invalid pid file")
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if err := proc.Kill(); err != nil {
		return fmt.Errorf("cannot kill sing-box (pid %d): %w", pid, err)
	}
	_ = os.Remove(pidFile)
	return nil
}

// IsRunning проверяет, жив ли процесс из pid-файла.
func IsRunning() bool {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return false
	}
	var pid int
	if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
		return false
	}
	_, err = os.FindProcess(pid)
	return err == nil
}