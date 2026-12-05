package singbox

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/StreetCatRU/steam-tunnel/internal/errs"
)

const pidFile = "sing-box.pid"


func Start(configPath string) error {
	bin, err := EnsureBinary()
	if err != nil {
		return err
	}
	cmd := exec.Command(bin, "run", "-c", configPath)
	cmd.Stdout = os.Stdout

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return errs.SingBoxStartFailed(err)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return errs.SingBoxStartFailed(err)
	}
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(cmd.Process.Pid)), 0o644); err != nil {
		return err
	}

	fatalCh := make(chan string, 1)
	stopCh := make(chan struct{})
	go func() {
		scanner := bufio.NewScanner(io.TeeReader(stderr, os.Stderr))
		for scanner.Scan() {
			select {
			case <-stopCh:
				return
			default:
			}
			line := scanner.Text()
			if strings.Contains(line, "FATAL") {
				select {
				case fatalCh <- line:
				default:
				}
			}
		}
	}()

	select {
	case line := <-fatalCh:
		close(stopCh)
		_ = cmd.Process.Kill()
		_ = os.Remove(pidFile)
		return errs.SingBoxFatal(line)
	case <-time.After(3 * time.Second):
		close(stopCh)
	}
	return cmd.Process.Release()
}


func Stop() error {
	pid, err := readPID()
	if err != nil {
		return errs.NotRunning()
	}
	if !processExists(pid) {
		_ = os.Remove(pidFile)
		return errs.StalePID()
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if err := proc.Kill(); err != nil {
		return fmt.Errorf("cannot kill sing-box (pid %d): %w", pid, err)
	}

	// Wait for process to exit, with timeout
	done := make(chan struct{})
	go func() {
		proc.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		proc.Kill() // force kill if it didn't exit
		<-done
	}

	_ = os.Remove(pidFile)
	return nil
}


func IsRunning() bool {
	pid, err := readPID()
	if err != nil {
		return false
	}
	return processExists(pid)
}

// ReadPID returns the sing-box PID from the pid file, or 0 on error.
func ReadPID() (int, error) {
	return readPID()
}

// BinaryPath returns the path to the sing-box binary.
func BinaryPath() (string, error) {
	return singBoxBinary()
}

// ConfigPath returns the path to the sing-box JSON config.
func ConfigPath() string {
	return "sing-box.json"
}

func readPID() (int, error) {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func processExists(pid int) bool {
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH").Output()
		if err != nil {
			return false
		}
		s := strings.TrimSpace(string(out))
		// tasklist /NH outputs "sing-box.exe   1234   Console    1    12,345,678 K"
		// match PID as a whole token to avoid "1" matching "1234"
		fields := strings.Fields(s)
		if len(fields) >= 2 {
			return fields[1] == strconv.Itoa(pid)
		}
		return false
	}
	err := exec.Command("kill", "-0", strconv.Itoa(pid)).Run()
	return err == nil
}


func singBoxBinary() (string, error) {
	name := "sing-box"
	if runtime.GOOS == "windows" {
		name = "sing-box.exe"
	}
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	return "", errs.SingBoxNotFound()
}