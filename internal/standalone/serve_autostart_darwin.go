//go:build darwin

package standalone

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func launchAgentPath(serviceID string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", launchdLabel(serviceID)+".plist"), nil
}

func installServeAutostart(spec serveAutostartSpec) error {
	plistPath, err := launchAgentPath(spec.ServiceID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o700); err != nil {
		return fmt.Errorf("create LaunchAgents directory: %w", err)
	}
	content := launchdPlistContent(spec, ensureDarwinPATH(os.Getenv("PATH")))
	if err := os.WriteFile(plistPath, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write LaunchAgent plist: %w", err)
	}
	return nil
}

func removeServeAutostart(workspacePath string) error {
	serviceID := workspaceServiceID(workspacePath)
	plistPath, err := launchAgentPath(serviceID)
	if err != nil {
		return err
	}
	if _, statErr := os.Stat(plistPath); errors.Is(statErr, os.ErrNotExist) {
		return nil
	}
	domainTarget := fmt.Sprintf("gui/%d/%s", os.Getuid(), launchdLabel(serviceID))
	_ = exec.Command("launchctl", "bootout", domainTarget).Run()
	if err := os.Remove(plistPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove LaunchAgent plist: %w", err)
	}
	return nil
}
