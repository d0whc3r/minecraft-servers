//go:build windows

package standalone

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const windowsAutostartScript = "serve-autostart.cmd"

func windowsTaskName(serviceID string) string {
	return "mcservers-serve-" + serviceID
}

func windowsLauncherPath(workspacePath string) string {
	return filepath.Join(workspacePath, workspaceDir, windowsAutostartScript)
}

func windowsLauncherContent(spec serveAutostartSpec) string {
	var b strings.Builder
	b.WriteString("@echo off\r\n")
	for _, key := range []string{"MCSERVERS_API_TOKEN", "CLOUDFLARE_TUNNEL_TOKEN"} {
		if val := spec.Env[key]; val != "" {
			fmt.Fprintf(&b, "set \"%s=%s\"\r\n", key, strings.ReplaceAll(val, `"`, `""`))
		}
	}
	parts := make([]string, 0, 1+len(spec.Args))
	parts = append(parts, `"`+spec.ExePath+`"`)
	for _, arg := range spec.Args {
		parts = append(parts, `"`+strings.ReplaceAll(arg, `"`, `""`)+`"`)
	}
	fmt.Fprintf(&b, "%s >> \"%s\" 2>&1\r\n", strings.Join(parts, " "), spec.LogPath)
	return b.String()
}

func installServeAutostart(spec serveAutostartSpec) error {
	scriptPath := windowsLauncherPath(spec.WorkDir)
	if err := os.WriteFile(scriptPath, []byte(windowsLauncherContent(spec)), 0o600); err != nil {
		return fmt.Errorf("write autostart launcher: %w", err)
	}
	cmd := exec.Command("schtasks.exe", "/Create", "/F", "/SC", "ONLOGON", "/TN", windowsTaskName(spec.ServiceID), "/TR", `"`+scriptPath+`"`)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("register Windows logon task: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func removeServeAutostart(workspacePath string) error {
	serviceID := workspaceServiceID(workspacePath)
	scriptPath := windowsLauncherPath(workspacePath)
	if _, statErr := os.Stat(scriptPath); errors.Is(statErr, os.ErrNotExist) {
		return nil
	}
	_ = exec.Command("schtasks.exe", "/Delete", "/F", "/TN", windowsTaskName(serviceID)).Run()
	if err := os.Remove(scriptPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove autostart launcher: %w", err)
	}
	return nil
}
