package standalone

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// ContainerRuntime identifies which container CLI drives the workspace.
type ContainerRuntime string

const (
	RuntimeAuto   ContainerRuntime = "auto"
	RuntimeDocker ContainerRuntime = "docker"
	RuntimePodman ContainerRuntime = "podman"
)

var (
	runtimeMu       sync.RWMutex
	runtimeOverride = RuntimeAuto
)

// SetRuntime configures the preferred container runtime ("auto", "docker", or "podman").
func SetRuntime(value string) error {
	rt, err := ParseRuntime(value)
	if err != nil {
		return err
	}
	runtimeMu.Lock()
	runtimeOverride = rt
	runtimeMu.Unlock()
	return nil
}

// ParseRuntime validates a runtime selector string.
func ParseRuntime(value string) (ContainerRuntime, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "auto":
		return RuntimeAuto, nil
	case "docker":
		return RuntimeDocker, nil
	case "podman":
		return RuntimePodman, nil
	default:
		return "", fmt.Errorf("unknown runtime %q: use auto, docker, or podman", value)
	}
}

func configuredRuntime() (ContainerRuntime, error) {
	runtimeMu.RLock()
	rt := runtimeOverride
	runtimeMu.RUnlock()
	if rt != RuntimeAuto {
		return rt, nil
	}
	if env := strings.TrimSpace(os.Getenv("MCSERVERS_RUNTIME")); env != "" {
		return ParseRuntime(env)
	}
	return RuntimeAuto, nil
}

// ResolveRuntime picks the container CLI binary (docker or podman) using the configured preference.
func ResolveRuntime() (ContainerRuntime, string, error) {
	return resolveRuntimeWithLookup(exec.LookPath, isPodmanBinary)
}

func resolveRuntimeWithLookup(
	lookPath func(string) (string, error),
	isPodman func(string) bool,
) (ContainerRuntime, string, error) {
	pref, err := configuredRuntime()
	if err != nil {
		return "", "", err
	}
	switch pref {
	case RuntimeDocker:
		bin, err := lookPath("docker")
		if err != nil {
			return "", "", errors.New("docker CLI not found on PATH (install Docker Engine/Desktop, OrbStack, Colima, or Rancher Desktop)")
		}
		if isPodman(bin) {
			return "", "", errors.New("docker on PATH is a Podman shim (podman-docker); use --runtime podman or --runtime auto")
		}
		return RuntimeDocker, bin, nil
	case RuntimePodman:
		bin, err := lookPath("podman")
		if err != nil {
			return "", "", errors.New("podman CLI not found on PATH")
		}
		return RuntimePodman, bin, nil
	default:
		if bin, err := lookPath("docker"); err == nil {
			if isPodman(bin) {
				// Prefer the native podman binary to avoid podman-docker emulation notices on stderr.
				if podmanBin, err := lookPath("podman"); err == nil {
					return RuntimePodman, podmanBin, nil
				}
				return RuntimePodman, bin, nil
			}
			return RuntimeDocker, bin, nil
		}
		if bin, err := lookPath("podman"); err == nil {
			return RuntimePodman, bin, nil
		}
		return "", "", errors.New("no supported container runtime found on PATH: install Docker (Engine/Desktop, OrbStack, Colima, Rancher Desktop) or Podman")
	}
}

func isPodmanBinary(bin string) bool {
	if resolved, err := filepath.EvalSymlinks(bin); err == nil {
		if strings.Contains(strings.ToLower(filepath.Base(resolved)), "podman") {
			return true
		}
	}
	out, err := exec.Command(bin, "--version").CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), "podman")
}

// ResolveSocket finds the Docker-compatible Unix socket path for mc-router and the web panel.
func ResolveSocket(ctx context.Context, rt ContainerRuntime, bin string) string {
	if explicit := strings.TrimSpace(os.Getenv("DOCKER_SOCKET")); explicit != "" {
		return explicit
	}
	if rt == RuntimePodman {
		if path, err := runtimeOutput(ctx, bin, "info", "--format", "{{.Host.RemoteSocket.Path}}"); err == nil {
			if sock := parseUnixSocket(path); sock != "" {
				return sock
			}
		}
		if xdg := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR")); xdg != "" {
			return filepath.Join(xdg, "podman", "podman.sock")
		}
		return "/run/podman/podman.sock"
	}
	if sock := parseUnixSocket(os.Getenv("DOCKER_HOST")); sock != "" {
		return sock
	}
	if host, err := runtimeOutput(ctx, bin, "context", "inspect", "--format", "{{.Endpoints.docker.Host}}"); err == nil {
		if sock := parseUnixSocket(host); sock != "" {
			return sock
		}
	}
	return "/var/run/docker.sock"
}

func parseUnixSocket(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if path, ok := strings.CutPrefix(trimmed, "unix://"); ok {
		return strings.TrimSpace(path)
	}
	if strings.HasPrefix(trimmed, "/") {
		return trimmed
	}
	return ""
}

func validatePodmanInfo(info string) error {
	fields := strings.Fields(info)
	if len(fields) < 2 {
		return fmt.Errorf("cannot determine Podman platform and socket status from %q", info)
	}
	if fields[0] != "linux" {
		return fmt.Errorf("Podman must run Linux containers; found %q", fields[0])
	}
	if !strings.EqualFold(fields[1], "true") {
		return errors.New("Podman API socket is not active (needed by mc-router): run `systemctl --user enable --now podman.socket` on Linux or start `podman machine`")
	}
	return nil
}
