//go:build linux

package standalone

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func systemdUnitPath(serviceID string) (string, error) {
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configHome = filepath.Join(home, ".config")
	}
	return filepath.Join(configHome, "systemd", "user", systemdUnitName(serviceID)), nil
}

func installServeAutostart(spec serveAutostartSpec) error {
	unitPath, err := systemdUnitPath(spec.ServiceID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o700); err != nil {
		return fmt.Errorf("create systemd user directory: %w", err)
	}
	if err := os.WriteFile(unitPath, []byte(systemdUnitContent(spec)), 0o600); err != nil {
		return fmt.Errorf("write systemd user unit: %w", err)
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return fmt.Errorf("systemctl not found; wrote %s but could not enable autostart", unitPath)
	}
	if err := exec.Command("systemctl", "--user", "daemon-reload").Run(); err != nil {
		return fmt.Errorf("systemctl --user daemon-reload: %w", err)
	}
	if err := exec.Command("systemctl", "--user", "enable", systemdUnitName(spec.ServiceID)).Run(); err != nil {
		return fmt.Errorf("systemctl --user enable: %w", err)
	}
	return nil
}

func removeServeAutostart(workspacePath string) error {
	serviceID := workspaceServiceID(workspacePath)
	unitPath, err := systemdUnitPath(serviceID)
	if err != nil {
		return err
	}
	if _, statErr := os.Stat(unitPath); errors.Is(statErr, os.ErrNotExist) {
		return nil
	}
	unit := systemdUnitName(serviceID)
	if _, err := exec.LookPath("systemctl"); err == nil {
		_ = exec.Command("systemctl", "--user", "disable", "--now", unit).Run()
		_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	}
	if err := os.Remove(unitPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove systemd user unit: %w", err)
	}
	return nil
}
