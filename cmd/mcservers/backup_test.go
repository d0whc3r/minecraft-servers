package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

func setupBackupCLIWorkspace(t *testing.T, names ...string) (string, standalone.Workspace) {
	t.Helper()
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	for _, name := range names {
		prof := catalog.Profile{
			ID:       name,
			Source:   "local",
			Revision: "r1",
			Env:      []byte("TYPE=VANILLA\nVERSION=1.21.4\nMEMORY=2G\n"),
		}
		if err := ws.Create(name, prof); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		dataFile := filepath.Join(dir, "servers", name, "data", "level.dat")
		if err := os.WriteFile(dataFile, []byte("world-"+name), 0o600); err != nil {
			t.Fatalf("seed %s data: %v", name, err)
		}
	}
	return dir, ws
}

func stubBackupRuntime(t *testing.T, states map[string]standalone.ContainerInfo, events *[]string) {
	t.Helper()
	origStates := backupContainerStates
	origStop := backupStopServer
	origStart := backupStartServer
	t.Cleanup(func() {
		backupContainerStates = origStates
		backupStopServer = origStop
		backupStartServer = origStart
	})
	backupContainerStates = func(context.Context, standalone.Workspace) (map[string]standalone.ContainerInfo, error) {
		return states, nil
	}
	backupStopServer = func(_ context.Context, _ standalone.Workspace, name string, _ io.Writer) error {
		if events != nil {
			*events = append(*events, "stop:"+name)
		}
		return nil
	}
	backupStartServer = func(_ context.Context, _ standalone.Workspace, name string, _ io.Writer) error {
		if events != nil {
			*events = append(*events, "start:"+name)
		}
		return nil
	}
}

func stubInteractive(t *testing.T, interactive bool) {
	t.Helper()
	orig := isInteractive
	t.Cleanup(func() { isInteractive = orig })
	isInteractive = func(io.Reader, io.Writer) bool { return interactive }
}

func TestBackupCLI(t *testing.T) {
	t.Run("single server with --yes and backup list", func(t *testing.T) {
		dir, ws := setupBackupCLIWorkspace(t, "survival", "creative")
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{}, nil)
		stubInteractive(t, false)

		var out, stderr bytes.Buffer
		err := runWithInput(context.Background(), []string{"--dir", dir, "backup", "survival", "--yes"}, strings.NewReader(""), &out, &stderr)
		if err != nil {
			t.Fatalf("backup survival --yes: %v (stderr: %s)", err, stderr.String())
		}
		if !strings.Contains(out.String(), "Backup summary (1 server(s)):") || !strings.Contains(out.String(), "Backup complete: 1 server(s) backed up.") {
			t.Fatalf("unexpected backup output:\n%s", out.String())
		}

		list, err := ws.ListBackups("survival")
		if err != nil || len(list) != 1 {
			t.Fatalf("expected 1 backup for survival, got %d (err %v)", len(list), err)
		}

		out.Reset()
		err = runWithInput(context.Background(), []string{"--dir", dir, "backup", "list"}, strings.NewReader(""), &out, &stderr)
		if err != nil {
			t.Fatalf("backup list: %v", err)
		}
		if !strings.Contains(out.String(), list[0].File) || !strings.Contains(out.String(), "creative (0 backup(s))") {
			t.Fatalf("unexpected backup list output:\n%s", out.String())
		}
	})

	t.Run("list of servers interactive confirm and cancel", func(t *testing.T) {
		dir, ws := setupBackupCLIWorkspace(t, "alpha", "beta", "gamma")
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{
			"beta": {State: "running"},
		}, nil)
		stubInteractive(t, true)

		// Cancel first
		var out, stderr bytes.Buffer
		err := runWithInput(context.Background(), []string{"--dir", dir, "backup", "alpha,beta"}, strings.NewReader("n\n"), &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "cancelled") {
			t.Fatalf("expected cancelled error, got %v", err)
		}
		if !strings.Contains(out.String(), "Warning: 1 server(s) are currently running (beta)") {
			t.Fatalf("expected running server warning in pre-flight summary:\n%s", out.String())
		}
		if list, _ := ws.ListBackups("alpha"); len(list) != 0 {
			t.Fatalf("cancelled backup should not create archives")
		}

		// Confirm
		out.Reset()
		err = runWithInput(context.Background(), []string{"--dir", dir, "backup", "alpha", "beta"}, strings.NewReader("y\n"), &out, &stderr)
		if err != nil {
			t.Fatalf("backup alpha beta: %v", err)
		}
		if list, _ := ws.ListBackups("alpha"); len(list) != 1 {
			t.Fatalf("expected 1 backup for alpha, got %d", len(list))
		}
		if list, _ := ws.ListBackups("beta"); len(list) != 1 {
			t.Fatalf("expected 1 backup for beta, got %d", len(list))
		}
		if list, _ := ws.ListBackups("gamma"); len(list) != 0 {
			t.Fatalf("expected 0 backups for gamma, got %d", len(list))
		}
	})

	t.Run("all servers with --stop stops and restarts running servers", func(t *testing.T) {
		dir, ws := setupBackupCLIWorkspace(t, "one", "two")
		var events []string
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{
			"one": {State: "running"},
			"two": {State: "exited"},
		}, &events)
		stubInteractive(t, false)

		var out, stderr bytes.Buffer
		err := runWithInput(context.Background(), []string{"--dir", dir, "backup", "--all", "--stop", "--yes"}, strings.NewReader(""), &out, &stderr)
		if err != nil {
			t.Fatalf("backup --all --stop --yes: %v", err)
		}
		if got := strings.Join(events, ","); got != "stop:one,start:one" {
			t.Fatalf("expected stop:one,start:one; got %q", got)
		}
		for _, name := range []string{"one", "two"} {
			if list, _ := ws.ListBackups(name); len(list) != 1 {
				t.Fatalf("expected 1 backup for %s, got %d", name, len(list))
			}
		}
	})

	t.Run("error paths: non-interactive without --yes and unknown server", func(t *testing.T) {
		dir, _ := setupBackupCLIWorkspace(t, "survival")
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{}, nil)
		stubInteractive(t, false)

		var out, stderr bytes.Buffer
		err := runWithInput(context.Background(), []string{"--dir", dir, "backup", "survival"}, strings.NewReader(""), &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "--yes") {
			t.Fatalf("expected non-interactive --yes error, got %v", err)
		}

		err = runWithInput(context.Background(), []string{"--dir", dir, "backup", "missing", "--yes"}, strings.NewReader(""), &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "not found") {
			t.Fatalf("expected server not found error, got %v", err)
		}

		err = runWithInput(context.Background(), []string{"--dir", dir, "backup", "--all", "survival", "--yes"}, strings.NewReader(""), &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "cannot be combined") {
			t.Fatalf("expected --all conflict error, got %v", err)
		}
	})
}

func TestRestoreCLI(t *testing.T) {
	t.Run("single server explicit archive with pre-flight info and --yes", func(t *testing.T) {
		dir, ws := setupBackupCLIWorkspace(t, "survival")
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{}, nil)
		stubInteractive(t, false)

		info, err := ws.Backup(context.Background(), "survival", nil)
		if err != nil {
			t.Fatal(err)
		}
		dataFile := filepath.Join(dir, "servers", "survival", "data", "level.dat")
		if err := os.WriteFile(dataFile, []byte("corrupted-world"), 0o600); err != nil {
			t.Fatal(err)
		}

		var out, stderr bytes.Buffer
		err = runWithInput(context.Background(), []string{"--dir", dir, "restore", "survival", info.File, "--yes"}, strings.NewReader(""), &out, &stderr)
		if err != nil {
			t.Fatalf("restore: %v (stderr: %s)", err, stderr.String())
		}
		if !strings.Contains(out.String(), "Restore summary (1 server(s)):") || !strings.Contains(out.String(), "verified (sha256)") {
			t.Fatalf("expected pre-flight summary and verified checksum in output:\n%s", out.String())
		}
		got, err := os.ReadFile(dataFile)
		if err != nil || string(got) != "world-survival" {
			t.Fatalf("restored data = %q (err %v), want world-survival", string(got), err)
		}
	})

	t.Run("interactive archive selection and confirmation", func(t *testing.T) {
		dir, ws := setupBackupCLIWorkspace(t, "survival")
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{}, nil)
		stubInteractive(t, true)

		if _, err := ws.Backup(context.Background(), "survival", nil); err != nil {
			t.Fatal(err)
		}
		dataFile := filepath.Join(dir, "servers", "survival", "data", "level.dat")
		if err := os.WriteFile(dataFile, []byte("modified"), 0o600); err != nil {
			t.Fatal(err)
		}

		var out, stderr bytes.Buffer
		err := runWithInput(context.Background(), []string{"--dir", dir, "restore", "survival"}, strings.NewReader("1\ny\n"), &out, &stderr)
		if err != nil {
			t.Fatalf("interactive restore: %v", err)
		}
		if !strings.Contains(out.String(), "Available backups for survival:") {
			t.Fatalf("expected backup list prompt:\n%s", out.String())
		}
		got, _ := os.ReadFile(dataFile)
		if string(got) != "world-survival" {
			t.Fatalf("restored data = %q, want world-survival", string(got))
		}
	})

	t.Run("restore --all and --latest with --stop for running server", func(t *testing.T) {
		dir, ws := setupBackupCLIWorkspace(t, "alpha", "beta")
		var events []string
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{
			"alpha": {State: "running"},
			"beta":  {State: "exited"},
		}, &events)
		stubInteractive(t, false)

		for _, name := range []string{"alpha", "beta"} {
			if _, err := ws.Backup(context.Background(), name, nil); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "servers", name, "data", "level.dat"), []byte("dirty"), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		// Without --stop, must reject running server
		var out, stderr bytes.Buffer
		err := runWithInput(context.Background(), []string{"--dir", dir, "restore", "--all", "--yes"}, strings.NewReader(""), &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "cannot restore running server") {
			t.Fatalf("expected running server error without --stop, got %v", err)
		}

		// With --stop, stops alpha, restores both, restarts alpha
		out.Reset()
		err = runWithInput(context.Background(), []string{"--dir", dir, "restore", "--all", "--stop", "--yes"}, strings.NewReader(""), &out, &stderr)
		if err != nil {
			t.Fatalf("restore --all --stop --yes: %v", err)
		}
		if got := strings.Join(events, ","); got != "stop:alpha,start:alpha" {
			t.Fatalf("expected stop:alpha,start:alpha; got %q", got)
		}
		for _, name := range []string{"alpha", "beta"} {
			got, _ := os.ReadFile(filepath.Join(dir, "servers", name, "data", "level.dat"))
			if string(got) != "world-"+name {
				t.Fatalf("server %s data = %q, want world-%s", name, string(got), name)
			}
		}
	})

	t.Run("error paths: bad checksum, missing file, cancelled prompt", func(t *testing.T) {
		dir, ws := setupBackupCLIWorkspace(t, "survival")
		stubBackupRuntime(t, map[string]standalone.ContainerInfo{}, nil)
		stubInteractive(t, true)

		info, err := ws.Backup(context.Background(), "survival", nil)
		if err != nil {
			t.Fatal(err)
		}

		// Cancel prompt
		var out, stderr bytes.Buffer
		err = runWithInput(context.Background(), []string{"--dir", dir, "restore", "survival", info.File}, strings.NewReader("n\n"), &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "cancelled") {
			t.Fatalf("expected cancelled error, got %v", err)
		}

		// Missing file
		err = runWithInput(context.Background(), []string{"--dir", dir, "restore", "survival", "missing.tar.gz", "--yes"}, strings.NewReader(""), &out, &stderr)
		if err == nil {
			t.Fatal("expected error for missing backup file")
		}

		// Corrupt checksum
		if err := os.WriteFile(info.Path+".sha256", []byte(strings.Repeat("f", 64)+"  "+info.File+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		err = runWithInput(context.Background(), []string{"--dir", dir, "restore", "survival", info.File, "--yes"}, strings.NewReader(""), &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
			t.Fatalf("expected checksum mismatch error, got %v", err)
		}
	})
}
