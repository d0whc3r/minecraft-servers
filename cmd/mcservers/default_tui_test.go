package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/ui"
	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
	"github.com/d0whc3r/minecraft-servers/internal/upgrade"
)

func TestDefaultCommandBehavior(t *testing.T) {
	origInteractive := isInteractive
	origLaunch := launchTUI
	t.Cleanup(func() {
		isInteractive = origInteractive
		launchTUI = origLaunch
	})

	t.Run("non-TTY with no args prints usage without launching TUI", func(t *testing.T) {
		isInteractive = func(io.Reader, io.Writer) bool { return false }
		launched := false
		launchTUI = func(ui.Service) error {
			launched = true
			return nil
		}

		var out, stderr bytes.Buffer
		if err := runWithInput(context.Background(), nil, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("runWithInput: %v", err)
		}
		if launched {
			t.Fatal("TUI must not launch in non-TTY mode")
		}
		if !strings.Contains(out.String(), "Usage: mcservers") {
			t.Fatalf("expected usage output, got %q", out.String())
		}
	})

	t.Run("explicit help prints usage even on TTY", func(t *testing.T) {
		isInteractive = func(io.Reader, io.Writer) bool { return true }
		launched := false
		launchTUI = func(ui.Service) error {
			launched = true
			return nil
		}

		var out, stderr bytes.Buffer
		if err := runWithInput(context.Background(), []string{"help"}, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("runWithInput help: %v", err)
		}
		if launched {
			t.Fatal("TUI must not launch on explicit help")
		}
		if !strings.Contains(out.String(), "Usage: mcservers") {
			t.Fatalf("expected usage output, got %q", out.String())
		}
	})

	t.Run("TTY with no args launches TUI with onboarding when uninitialized", func(t *testing.T) {
		dir := t.TempDir()
		isInteractive = func(io.Reader, io.Writer) bool { return true }
		var gotSvc ui.Service
		launchTUI = func(svc ui.Service) error {
			gotSvc = svc
			return nil
		}

		var out, stderr bytes.Buffer
		if err := runWithInput(context.Background(), []string{"--dir", dir}, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("runWithInput: %v", err)
		}
		if gotSvc == nil {
			t.Fatal("expected launchTUI to be called")
		}
		ws, ok := gotSvc.(ui.WorkspaceService)
		if !ok {
			t.Fatal("expected service to implement ui.WorkspaceService")
		}
		if ws.Initialized() {
			t.Fatal("expected uninitialized workspace service for onboarding")
		}
	})

	t.Run("TTY with no args launches initialized TUI when workspace exists", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init workspace: %v", err)
		}
		isInteractive = func(io.Reader, io.Writer) bool { return true }
		var gotSvc ui.Service
		launchTUI = func(svc ui.Service) error {
			gotSvc = svc
			return nil
		}

		var out, stderr bytes.Buffer
		if err := runWithInput(context.Background(), []string{"--dir", dir}, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("runWithInput: %v", err)
		}
		ws, ok := gotSvc.(ui.WorkspaceService)
		if !ok || !ws.Initialized() {
			t.Fatalf("expected initialized WorkspaceService, got ok=%v", ok)
		}
	})
}

func TestStartAutoCreateFromCatalog(t *testing.T) {
	t.Run("official:vanilla auto-creates missing server and reuses on second call", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init: %v", err)
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			t.Fatalf("open: %v", err)
		}

		var out bytes.Buffer
		name, err := ensureStartTarget(dir, ws, "official:vanilla", &out)
		if err != nil {
			t.Fatalf("ensureStartTarget official:vanilla: %v", err)
		}
		if name != "vanilla" {
			t.Fatalf("name = %q, want vanilla", name)
		}
		if !strings.Contains(out.String(), "Created vanilla from official:vanilla") {
			t.Fatalf("expected creation notice, got %q", out.String())
		}
		localProfile := filepath.Join(dir, "profiles", "vanilla.env")
		rawProfile, err := os.ReadFile(localProfile)
		if err != nil {
			t.Fatalf("expected local profile %s to be created on first start: %v", localProfile, err)
		}
		if _, err := catalog.ValidateEnv(rawProfile); err != nil {
			t.Fatalf("created local profile is invalid: %v", err)
		}

		// Modify local profile and verify a second start does not overwrite it.
		customProfile := append(rawProfile, []byte("\n# custom user tweak\n")...)
		if err := os.WriteFile(localProfile, customProfile, 0o600); err != nil {
			t.Fatal(err)
		}

		out.Reset()
		name, err = ensureStartTarget(dir, ws, "official:vanilla", &out)
		if err != nil {
			t.Fatalf("second ensureStartTarget: %v", err)
		}
		if name != "vanilla" || out.Len() != 0 {
			t.Fatalf("expected existing server reuse without recreating, name=%q out=%q", name, out.String())
		}
		afterProfile, err := os.ReadFile(localProfile)
		if err != nil || !bytes.Equal(afterProfile, customProfile) {
			t.Fatalf("second start overwrote existing local profile")
		}
	})

	t.Run("unqualified official ID auto-creates missing server and local profile", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init: %v", err)
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			t.Fatalf("open: %v", err)
		}

		var out bytes.Buffer
		name, err := ensureStartTarget(dir, ws, "vanilla", &out)
		if err != nil {
			t.Fatalf("ensureStartTarget vanilla: %v", err)
		}
		if name != "vanilla" {
			t.Fatalf("name = %q, want vanilla", name)
		}
		if _, err := ws.Instance("vanilla"); err != nil {
			t.Fatalf("expected vanilla instance to exist: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "profiles", "vanilla.env")); err != nil {
			t.Fatalf("expected profiles/vanilla.env to exist: %v", err)
		}

		// Second start with unqualified name reuses the existing instance without ambiguity.
		out.Reset()
		name, err = ensureStartTarget(dir, ws, "vanilla", &out)
		if err != nil || name != "vanilla" {
			t.Fatalf("second unqualified start failed: name=%q err=%v", name, err)
		}
	})

	t.Run("starting existing official server creates missing local profile", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init: %v", err)
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		if err := ws.Create("vanilla", catalog.Profile{
			ID:       "vanilla",
			Source:   "official",
			Revision: "v1.0.0",
			Env:      []byte("TYPE=VANILLA\nVERSION=1.21.4\nMEMORY=2G\n"),
		}); err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		name, err := ensureStartTarget(dir, ws, "vanilla", &out)
		if err != nil || name != "vanilla" {
			t.Fatalf("ensureStartTarget existing official server: name=%q err=%v", name, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "profiles", "vanilla.env")); err != nil {
			t.Fatalf("expected profiles/vanilla.env to be created for existing official server: %v", err)
		}
	})

	t.Run("ambiguous profile returns error", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init: %v", err)
		}
		localProfile := filepath.Join(dir, "profiles", "vanilla.env")
		if err := os.WriteFile(localProfile, []byte("TYPE=VANILLA\nVERSION=1.21.4\nMEMORY=4G\n"), 0o600); err != nil {
			t.Fatalf("write local profile: %v", err)
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			t.Fatalf("open: %v", err)
		}

		var out bytes.Buffer
		_, err = ensureStartTarget(dir, ws, "vanilla", &out)
		if err == nil || !strings.Contains(err.Error(), "ambiguous") {
			t.Fatalf("expected ambiguous error, got %v", err)
		}
	})

	t.Run("unknown target returns clear error", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init: %v", err)
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			t.Fatalf("open: %v", err)
		}

		var out bytes.Buffer
		_, err = ensureStartTarget(dir, ws, "nonexistent-pack-xyz", &out)
		if err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Fatalf("expected clear missing error, got %v", err)
		}

		_, err = ensureStartTarget(dir, ws, "official:nonexistent-pack-xyz", &out)
		if err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Fatalf("expected clear missing profile error, got %v", err)
		}
	})
}

func TestServeDaemonLifecycle(t *testing.T) {
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	// Status & stop when not running.
	var out, stderr bytes.Buffer
	if err := runServe(context.Background(), dir, []string{"status"}, &out, &stderr); err != nil {
		t.Fatalf("serve status: %v", err)
	}
	if !strings.Contains(out.String(), "not running") {
		t.Fatalf("expected not running, got %q", out.String())
	}

	out.Reset()
	if err := runServe(context.Background(), dir, []string{"stop"}, &out, &stderr); err != nil {
		t.Fatalf("serve stop: %v", err)
	}
	if !strings.Contains(out.String(), "not running") {
		t.Fatalf("expected not running on stop, got %q", out.String())
	}

	// Invalid args return errors.
	if err := runServe(context.Background(), dir, []string{"status", "extra"}, &out, &stderr); err == nil {
		t.Fatal("expected error for extra args on serve status")
	}
	if err := runServe(context.Background(), dir, []string{"--port", "99999"}, &out, &stderr); err == nil {
		t.Fatal("expected error for out-of-range port")
	}

	// Stale PID is cleaned up automatically by status.
	stale := standalone.ServeState{
		PID:       9999999,
		Listen:    "127.0.0.1:8080",
		URL:       "http://127.0.0.1:8080",
		Token:     "stale-token",
		LogFile:   ws.ServeLogPath(),
		StartedAt: time.Now().UTC(),
	}
	if err := ws.SaveServeState(stale); err != nil {
		t.Fatalf("save stale state: %v", err)
	}
	out.Reset()
	if err := runServe(context.Background(), dir, []string{"status"}, &out, &stderr); err != nil {
		t.Fatalf("serve status with stale pid: %v", err)
	}
	if !strings.Contains(out.String(), "not running") {
		t.Fatalf("expected stale pid to report not running, got %q", out.String())
	}
	if _, err := os.Stat(ws.ServeStatePath()); !os.IsNotExist(err) {
		t.Fatalf("expected stale serve.json to be removed, stat err=%v", err)
	}

	if runtime.GOOS == "windows" {
		return
	}

	// Live process status & stop lifecycle.
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start dummy daemon process: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	live := standalone.ServeState{
		PID:       cmd.Process.Pid,
		Listen:    "127.0.0.1:18080",
		URL:       "http://127.0.0.1:18080",
		Token:     "secret-token-123",
		LogFile:   ws.ServeLogPath(),
		StartedAt: time.Now().UTC(),
	}
	if err := ws.SaveServeState(live); err != nil {
		t.Fatalf("save live state: %v", err)
	}

	out.Reset()
	if err := runServe(context.Background(), dir, []string{"status"}, &out, &stderr); err != nil {
		t.Fatalf("serve status live: %v", err)
	}
	if !strings.Contains(out.String(), "http://127.0.0.1:18080") || !strings.Contains(out.String(), "secret-token-123") {
		t.Fatalf("status output missing URL or token: %q", out.String())
	}

	out.Reset()
	if err := runServe(context.Background(), dir, []string{"stop"}, &out, &stderr); err != nil {
		t.Fatalf("serve stop live: %v", err)
	}
	_ = cmd.Wait()
	if !strings.Contains(out.String(), "Stopped management API") {
		t.Fatalf("expected stopped confirmation, got %q", out.String())
	}
	if _, err := os.Stat(ws.ServeStatePath()); !os.IsNotExist(err) {
		t.Fatalf("expected serve.json removed after stop, err=%v", err)
	}
}

func TestUpgradeEnsuresDefaultsEnv(t *testing.T) {
	origUpgrade := upgradeRunner
	t.Cleanup(func() { upgradeRunner = origUpgrade })
	upgradeRunner = func(_ context.Context, _ upgrade.Options) (upgrade.Result, error) {
		return upgrade.Result{Tag: "v9.9.9", Updated: false}, nil
	}

	t.Run("creates missing defaults.env in initialized workspace without overwriting", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatal(err)
		}
		defaultsPath := filepath.Join(dir, "defaults.env")
		if err := os.Remove(defaultsPath); err != nil {
			t.Fatal(err)
		}

		var out, stderr bytes.Buffer
		if err := runWithInput(context.Background(), []string{"--dir", dir, "upgrade", "--no-completion"}, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("upgrade failed: %v", err)
		}
		if _, err := os.Stat(defaultsPath); err != nil {
			t.Fatalf("expected upgrade to create defaults.env: %v", err)
		}
		if !strings.Contains(out.String(), "defaults.env") {
			t.Fatalf("expected upgrade output to mention defaults.env, got %q", out.String())
		}

		custom := []byte("TZ=UTC\n")
		if err := os.WriteFile(defaultsPath, custom, 0o600); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		if err := runWithInput(context.Background(), []string{"--dir", dir, "upgrade", "--no-completion"}, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("second upgrade failed: %v", err)
		}
		got, err := os.ReadFile(defaultsPath)
		if err != nil || !bytes.Equal(got, custom) {
			t.Fatalf("upgrade overwrote existing defaults.env: got %q", string(got))
		}
	})

	t.Run("skips defaults.env when workspace is not initialized", func(t *testing.T) {
		dir := t.TempDir()
		var out, stderr bytes.Buffer
		if err := runWithInput(context.Background(), []string{"--dir", dir, "upgrade", "--no-completion"}, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("upgrade on uninitialized dir failed: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "defaults.env")); !os.IsNotExist(err) {
			t.Fatalf("expected no defaults.env in uninitialized dir, stat err=%v", err)
		}
	})
}
