package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompletionInstallAndVerifyZshBashFish(t *testing.T) {
	t.Run("zsh idempotent install, status, and clean uninstall", func(t *testing.T) {
		home := t.TempDir()
		zshrc := filepath.Join(home, ".zshrc")
		original := "export PATH=\"$HOME/.local/bin:$PATH\"\n"
		if err := os.WriteFile(zshrc, []byte(original), 0o644); err != nil {
			t.Fatalf("seed .zshrc: %v", err)
		}
		env := shellEnv{Home: home, Shell: "/bin/zsh"}

		var out, stderr bytes.Buffer
		if err := runCompletionActionWithEnv("install", nil, env, &out, &stderr); err != nil {
			t.Fatalf("first install failed: %v", err)
		}
		// Second install must be idempotent (no duplicate marker blocks).
		out.Reset()
		if err := runCompletionActionWithEnv("install", nil, env, &out, &stderr); err != nil {
			t.Fatalf("second install failed: %v", err)
		}

		rcRaw, err := os.ReadFile(zshrc)
		if err != nil {
			t.Fatalf("read .zshrc: %v", err)
		}
		rcText := string(rcRaw)
		if strings.Count(rcText, completionMarkerStart) != 1 {
			t.Fatalf("expected exactly 1 start marker in .zshrc, got:\n%s", rcText)
		}
		if !strings.Contains(rcText, original) {
			t.Fatalf("expected original .zshrc content preserved, got:\n%s", rcText)
		}

		// status verifies active completion.
		out.Reset()
		if err := runCompletionActionWithEnv("status", nil, env, &out, &stderr); err != nil {
			t.Fatalf("status failed: %v", err)
		}
		if !strings.Contains(out.String(), "is active") {
			t.Fatalf("expected active message, got %q", out.String())
		}

		// uninstall removes only the managed block and script.
		out.Reset()
		if err := runCompletionActionWithEnv("uninstall", nil, env, &out, &stderr); err != nil {
			t.Fatalf("uninstall failed: %v", err)
		}
		rcAfter, err := os.ReadFile(zshrc)
		if err != nil {
			t.Fatalf("read .zshrc after uninstall: %v", err)
		}
		if strings.Contains(string(rcAfter), completionMarkerStart) {
			t.Fatalf("expected managed block removed, got:\n%s", string(rcAfter))
		}
		if strings.TrimSpace(string(rcAfter)) != strings.TrimSpace(original) {
			t.Fatalf("expected original .zshrc restored, got %q", string(rcAfter))
		}
		if _, err := os.Lstat(completionScriptPath(env, "zsh")); !os.IsNotExist(err) {
			t.Fatalf("expected zsh completion script removed, stat err=%v", err)
		}
	})

	t.Run("bash install and verify", func(t *testing.T) {
		home := t.TempDir()
		env := shellEnv{Home: home, Shell: "/bin/bash"}
		res, err := installShellCompletion(env, "")
		if err != nil {
			t.Fatalf("bash install failed: %v", err)
		}
		if !res.Verified || res.Shell != "bash" {
			t.Fatalf("unexpected result: %+v", res)
		}
		if err := verifyShellCompletion(env, "bash"); err != nil {
			t.Fatalf("verify bash failed: %v", err)
		}
	})

	t.Run("fish install and verify", func(t *testing.T) {
		home := t.TempDir()
		env := shellEnv{Home: home, Shell: "/usr/bin/fish"}
		res, err := installShellCompletion(env, "")
		if err != nil {
			t.Fatalf("fish install failed: %v", err)
		}
		if !res.Verified || res.Shell != "fish" || res.RCPath != "" {
			t.Fatalf("unexpected fish result: %+v", res)
		}
		if err := verifyShellCompletion(env, "fish"); err != nil {
			t.Fatalf("verify fish failed: %v", err)
		}
	})
}

func TestCompletionInstallRejectsSymlinkAndUnknownShell(t *testing.T) {
	home := t.TempDir()
	env := shellEnv{Home: home, Shell: "/bin/zsh"}

	// Create a symlink at the completion script path pointing to a sensitive file.
	victim := filepath.Join(home, "victim.txt")
	if err := os.WriteFile(victim, []byte("keep-me"), 0o600); err != nil {
		t.Fatalf("write victim: %v", err)
	}
	scriptPath := completionScriptPath(env, "zsh")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Symlink(victim, scriptPath); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	if _, err := installShellCompletion(env, "zsh"); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("expected symlink rejection error, got %v", err)
	}
	got, _ := os.ReadFile(victim)
	if string(got) != "keep-me" {
		t.Fatalf("victim file was modified through symlink: %q", string(got))
	}

	// Unsupported shell rejected.
	if _, err := installShellCompletion(env, "tcsh"); err == nil {
		t.Fatal("expected error for unsupported shell tcsh")
	}
}

func TestUninstallRemovesBinaryAndPreservesWorkspaceByDefault(t *testing.T) {
	home := t.TempDir()
	binPath := filepath.Join(home, ".local", "bin", "mcservers")
	wsDir := filepath.Join(home, "minecraft-servers")
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir bin: %v", err)
	}
	if err := os.WriteFile(binPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}
	if err := os.MkdirAll(wsDir, 0o700); err != nil {
		t.Fatalf("mkdir workspace: %v", err)
	}

	env := shellEnv{Home: home, Shell: "/bin/zsh"}
	if _, err := installShellCompletion(env, "zsh"); err != nil {
		t.Fatalf("install completion: %v", err)
	}

	// --purge-workspace without --yes must fail before deleting anything.
	var out, stderr bytes.Buffer
	err := runUninstallWithConfig(uninstallConfig{
		WorkspaceDir:   wsDir,
		ExecutablePath: binPath,
		Env:            env,
	}, []string{"--purge-workspace"}, &out, &stderr)
	if err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatalf("expected --yes requirement error, got %v", err)
	}
	if _, statErr := os.Stat(wsDir); statErr != nil {
		t.Fatalf("workspace should still exist: %v", statErr)
	}

	// Default uninstall removes completion and binary, preserves workspace.
	out.Reset()
	if err := runUninstallWithConfig(uninstallConfig{
		WorkspaceDir:   wsDir,
		ExecutablePath: binPath,
		Env:            env,
	}, nil, &out, &stderr); err != nil {
		t.Fatalf("default uninstall failed: %v", err)
	}
	if _, statErr := os.Stat(binPath); !os.IsNotExist(statErr) {
		t.Fatalf("expected binary removed, stat err=%v", statErr)
	}
	if _, statErr := os.Stat(wsDir); statErr != nil {
		t.Fatalf("expected workspace preserved by default, stat err=%v", statErr)
	}

	// --purge-workspace --yes removes workspace too.
	out.Reset()
	if err := runUninstallWithConfig(uninstallConfig{
		WorkspaceDir:   wsDir,
		ExecutablePath: binPath,
		Env:            env,
	}, []string{"--purge-workspace", "--yes"}, &out, &stderr); err != nil {
		t.Fatalf("purge uninstall failed: %v", err)
	}
	if _, statErr := os.Stat(wsDir); !os.IsNotExist(statErr) {
		t.Fatalf("expected workspace purged, stat err=%v", statErr)
	}
}
