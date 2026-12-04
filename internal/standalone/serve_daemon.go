package standalone

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	serveStateFile = "serve.json"
	serveLogFile   = "serve.log"
)

// ServeState records a background `mcservers serve` daemon bound to a workspace.
type ServeState struct {
	PID       int       `json:"pid"`
	Listen    string    `json:"listen"`
	URL       string    `json:"url"`
	Token     string    `json:"token"`
	LogFile   string    `json:"logFile"`
	StartedAt time.Time `json:"startedAt"`
}

// ServeStatePath returns the path to the persisted background serve metadata.
func (w Workspace) ServeStatePath() string {
	return filepath.Join(w.dir, workspaceDir, serveStateFile)
}

// ServeLogPath returns the path to the background serve log file.
func (w Workspace) ServeLogPath() string {
	return filepath.Join(w.dir, workspaceDir, serveLogFile)
}

// ServeStatus inspects the persisted daemon state and clears stale entries
// whose process is no longer alive.
func (w Workspace) ServeStatus() (ServeState, bool, error) {
	raw, err := os.ReadFile(w.ServeStatePath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ServeState{}, false, nil
		}
		return ServeState{}, false, err
	}
	var state ServeState
	if err := json.Unmarshal(raw, &state); err != nil {
		_ = os.Remove(w.ServeStatePath())
		return ServeState{}, false, fmt.Errorf("corrupt %s (removed): %w", serveStateFile, err)
	}
	if state.PID <= 0 || !processAlive(state.PID) {
		_ = os.Remove(w.ServeStatePath())
		return ServeState{}, false, nil
	}
	return state, true, nil
}

// SaveServeState writes serve daemon metadata with owner-only permissions.
func (w Workspace) SaveServeState(state ServeState) error {
	return writeJSON(w.ServeStatePath(), state)
}

// ClearServeState removes serve.json when pid is 0 or matches the stored PID.
func (w Workspace) ClearServeState(pid int) error {
	if pid > 0 {
		raw, err := os.ReadFile(w.ServeStatePath())
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		var state ServeState
		if err := json.Unmarshal(raw, &state); err == nil && state.PID != pid {
			return nil
		}
	}
	err := os.Remove(w.ServeStatePath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// StopServe terminates a running background serve daemon and removes its state file.
func (w Workspace) StopServe() (ServeState, bool, error) {
	state, running, err := w.ServeStatus()
	if err != nil || !running {
		return ServeState{}, false, err
	}
	if err := terminateProcess(state.PID); err != nil {
		if !processAlive(state.PID) {
			_ = w.ClearServeState(state.PID)
			return state, true, nil
		}
		return state, false, fmt.Errorf("stop serve daemon (PID %d): %w", state.PID, err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !processAlive(state.PID) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if processAlive(state.PID) {
		if proc, err := os.FindProcess(state.PID); err == nil {
			_ = proc.Kill()
		}
	}
	_ = w.ClearServeState(state.PID)
	return state, true, nil
}

// StartServeDaemon launches `mcservers serve` as a detached background process
// and waits briefly to confirm it bound its listener without exiting early.
func (w Workspace) StartServeDaemon(exePath string, serveArgs []string, listenAddr, token string) (ServeState, error) {
	if state, running, err := w.ServeStatus(); err != nil {
		return ServeState{}, err
	} else if running {
		return state, fmt.Errorf("management API is already running (PID %d) at %s", state.PID, state.URL)
	}

	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return ServeState{}, fmt.Errorf("resolve executable path: %w", err)
		}
	}

	logPath := w.ServeLogPath()
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return ServeState{}, fmt.Errorf("open serve log %s: %w", logPath, err)
	}

	args := append([]string{"--dir", w.dir, "serve"}, serveArgs...)
	cmd := exec.Command(exePath, args...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Stdin = nil
	detachProcess(cmd)

	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return ServeState{}, fmt.Errorf("start background serve: %w", err)
	}
	_ = logFile.Close()

	pid := cmd.Process.Pid
	exitCh := make(chan error, 1)
	go func() {
		exitCh <- cmd.Wait()
	}()

	probeAddr := serveProbeAddr(listenAddr)
	deadline := time.Now().Add(2 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		select {
		case err := <-exitCh:
			detail := readTail(logPath, 400)
			if detail != "" {
				return ServeState{}, fmt.Errorf("background serve exited immediately (%v): %s", err, detail)
			}
			return ServeState{}, fmt.Errorf("background serve exited immediately: %w", err)
		default:
		}
		conn, dialErr := net.DialTimeout("tcp", probeAddr, 100*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			ready = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	if !ready {
		select {
		case err := <-exitCh:
			detail := readTail(logPath, 400)
			if detail != "" {
				return ServeState{}, fmt.Errorf("background serve failed (%v): %s", err, detail)
			}
			return ServeState{}, fmt.Errorf("background serve failed: %w", err)
		default:
		}
	}

	state := ServeState{
		PID:       pid,
		Listen:    listenAddr,
		URL:       "http://" + serveDisplayAddr(listenAddr),
		Token:     token,
		LogFile:   logPath,
		StartedAt: time.Now().UTC(),
	}
	if err := w.SaveServeState(state); err != nil {
		return state, err
	}
	return state, nil
}

func serveProbeAddr(listenAddr string) string {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return listenAddr
	}
	if host == "" || host == "0.0.0.0" {
		return net.JoinHostPort("127.0.0.1", port)
	}
	if host == "::" {
		return net.JoinHostPort("::1", port)
	}
	return listenAddr
}

func serveDisplayAddr(listenAddr string) string {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return listenAddr
	}
	if host == "" {
		return net.JoinHostPort("127.0.0.1", port)
	}
	return listenAddr
}

func readTail(path string, maxBytes int) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	if len(raw) > maxBytes {
		raw = raw[len(raw)-maxBytes:]
	}
	return strings.TrimSpace(string(raw))
}
