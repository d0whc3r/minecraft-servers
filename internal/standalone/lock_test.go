package standalone

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceLockExcludesConcurrentAndRecoversLegacyDir(t *testing.T) {
	ws := testWorkspace(t)
	lockPath := filepath.Join(ws.dir, workspaceDir, "operation.lock")

	// Simulate a legacy operation.lock directory left behind after a reboot/crash.
	if err := os.Mkdir(lockPath, 0o700); err != nil {
		t.Fatalf("create legacy lock dir: %v", err)
	}

	unlock, err := ws.lock()
	if err != nil {
		t.Fatalf("expected legacy lock dir to be recovered automatically, got: %v", err)
	}

	// Second concurrent acquisition in the same process must fail fast.
	if _, err := ws.lock(); err == nil || !strings.Contains(err.Error(), "workspace operation in progress") {
		t.Fatalf("expected busy lock error, got: %v", err)
	}

	// Unlock must be idempotent and allow the next operation to acquire.
	unlock()
	unlock()

	unlock2, err := ws.lock()
	if err != nil {
		t.Fatalf("expected lock acquisition after release, got: %v", err)
	}
	unlock2()
}

func TestWorkspaceLockReleasedOnAbruptProcessExit(t *testing.T) {
	if os.Getenv("MCSERVERS_LOCK_HELPER_DIR") != "" {
		ws, err := Open(os.Getenv("MCSERVERS_LOCK_HELPER_DIR"))
		if err != nil {
			t.Fatalf("helper open workspace: %v", err)
		}
		if _, err := ws.lock(); err != nil {
			t.Fatalf("helper lock: %v", err)
		}
		// Signal parent that the lock is held, then wait until killed (never calling unlock).
		_, _ = os.Stdout.WriteString("LOCKED\n")
		_, _ = bufio.NewReader(os.Stdin).ReadByte()
		os.Exit(1)
	}

	ws := testWorkspace(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestWorkspaceLockReleasedOnAbruptProcessExit$")
	cmd.Env = append(os.Environ(), "MCSERVERS_LOCK_HELPER_DIR="+ws.dir)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "LOCKED" {
		t.Fatalf("helper did not acquire lock: line=%q err=%v", line, err)
	}

	// While child process holds the kernel lock, parent must be rejected.
	if _, err := ws.lock(); err == nil || !strings.Contains(err.Error(), "workspace operation in progress") {
		t.Fatalf("expected busy lock while child holds it, got: %v", err)
	}

	// Kill child abruptly (simulating crash / PC reboot without unlock).
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("kill helper: %v", err)
	}
	_ = cmd.Wait()

	// Kernel must have released the lock automatically.
	unlock, err := ws.lock()
	if err != nil {
		t.Fatalf("expected lock to be immediately available after abrupt exit, got: %v", err)
	}
	unlock()
}
