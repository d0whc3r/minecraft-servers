package standalone

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRuntimeSelectionAndLookup(t *testing.T) {
	t.Cleanup(func() { _ = SetRuntime("auto") })
	t.Setenv("MCSERVERS_RUNTIME", "")

	if _, err := ParseRuntime("nerdctl"); err == nil {
		t.Fatal("expected error for unsupported runtime")
	}

	neverPodman := func(string) bool { return false }
	alwaysPodman := func(string) bool { return true }

	// Auto prefers docker when both exist and docker is real Docker.
	rt, bin, err := resolveRuntimeWithLookup(func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}, neverPodman)
	if err != nil || rt != RuntimeDocker || bin != "/usr/bin/docker" {
		t.Fatalf("expected docker, got rt=%q bin=%q err=%v", rt, bin, err)
	}

	// Auto falls back to podman when only podman exists.
	rt, bin, err = resolveRuntimeWithLookup(func(name string) (string, error) {
		if name == "podman" {
			return "/usr/bin/podman", nil
		}
		return "", errors.New("not found")
	}, neverPodman)
	if err != nil || rt != RuntimePodman || bin != "/usr/bin/podman" {
		t.Fatalf("expected podman fallback, got rt=%q bin=%q err=%v", rt, bin, err)
	}

	// Auto switches to native podman when docker on PATH is a podman-docker shim.
	rt, bin, err = resolveRuntimeWithLookup(func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}, alwaysPodman)
	if err != nil || rt != RuntimePodman || bin != "/usr/bin/podman" {
		t.Fatalf("expected native podman for podman-docker shim, got rt=%q bin=%q err=%v", rt, bin, err)
	}

	// Auto uses the shim itself as RuntimePodman when podman is not separately on PATH.
	rt, bin, err = resolveRuntimeWithLookup(func(name string) (string, error) {
		if name == "docker" {
			return "/usr/bin/docker", nil
		}
		return "", errors.New("not found")
	}, alwaysPodman)
	if err != nil || rt != RuntimePodman || bin != "/usr/bin/docker" {
		t.Fatalf("expected shim as RuntimePodman, got rt=%q bin=%q err=%v", rt, bin, err)
	}

	// Forced docker rejects a podman-docker shim with a clear error.
	if err := SetRuntime("docker"); err != nil {
		t.Fatalf("set runtime: %v", err)
	}
	if _, _, err := resolveRuntimeWithLookup(func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}, alwaysPodman); err == nil || !strings.Contains(err.Error(), "podman-docker") {
		t.Fatalf("expected podman-docker error when forcing docker, got %v", err)
	}

	// Explicit override forces podman even when docker exists.
	if err := SetRuntime("podman"); err != nil {
		t.Fatalf("set runtime: %v", err)
	}
	rt, bin, err = resolveRuntimeWithLookup(func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}, neverPodman)
	if err != nil || rt != RuntimePodman || bin != "/usr/bin/podman" {
		t.Fatalf("expected forced podman, got rt=%q bin=%q err=%v", rt, bin, err)
	}
}

func TestRuntimePodmanShimDetection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shims are Unix-only")
	}
	dir := t.TempDir()

	writeExec := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return path
	}

	shim := writeExec("docker-shim", "#!/bin/sh\necho 'Emulate Docker CLI using podman.' >&2\necho 'podman version 5.2.0'\n")
	if !isPodmanBinary(shim) {
		t.Fatal("expected podman-docker wrapper script to be detected as podman")
	}

	realDocker := writeExec("docker-real", "#!/bin/sh\necho 'Docker version 28.0.1, build abcdef'\n")
	if isPodmanBinary(realDocker) {
		t.Fatal("expected real docker binary not to be detected as podman")
	}

	podmanTarget := writeExec("podman", "#!/bin/sh\necho 'podman version 5.2.0'\n")
	symlink := filepath.Join(dir, "docker-link")
	if err := os.Symlink(podmanTarget, symlink); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if !isPodmanBinary(symlink) {
		t.Fatal("expected symlink to podman to be detected as podman")
	}
}

func TestDoctorPodman(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shims are Unix-only")
	}
	t.Cleanup(func() { _ = SetRuntime("auto") })
	t.Setenv("MCSERVERS_RUNTIME", "")

	dir := t.TempDir()
	// Fake podman rejects {{.Host.Os}} just like real Podman's *define.HostInfo.
	podmanScript := `#!/bin/sh
if [ "$1" = "--version" ]; then
  echo "podman version 5.2.0"
  exit 0
fi
if [ "$1" = "compose" ] && [ "$2" = "version" ]; then
  echo "podman-compose version 1.2.0"
  exit 0
fi
if [ "$1" = "info" ] && [ "$2" = "--format" ] && [ "$3" = "{{.Host.OS}} {{.Host.RemoteSocket.Exists}}" ]; then
  echo "linux true"
  exit 0
fi
echo "Error: unexpected podman args: $*" >&2
exit 125
`
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(podmanScript), 0o755); err != nil {
		t.Fatalf("write fake podman: %v", err)
	}
	// Install a podman-docker shim as "docker" ahead of everything else in PATH.
	dockerShim := "#!/bin/sh\nexec \"" + filepath.Join(dir, "podman") + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(dockerShim), 0o755); err != nil {
		t.Fatalf("write fake docker shim: %v", err)
	}
	t.Setenv("PATH", dir)

	if err := Doctor(context.Background()); err != nil {
		t.Fatalf("Doctor with podman-docker shim in auto mode failed: %v", err)
	}
	if err := SetRuntime("podman"); err != nil {
		t.Fatalf("set runtime podman: %v", err)
	}
	if err := Doctor(context.Background()); err != nil {
		t.Fatalf("Doctor with explicit podman failed: %v", err)
	}
}

func TestResolveSocket(t *testing.T) {
	t.Setenv("DOCKER_SOCKET", "/custom/docker.sock")
	if got := ResolveSocket(context.Background(), RuntimeDocker, "docker"); got != "/custom/docker.sock" {
		t.Fatalf("expected explicit DOCKER_SOCKET, got %q", got)
	}

	t.Setenv("DOCKER_SOCKET", "")
	t.Setenv("DOCKER_HOST", "unix:///Users/test/.orbstack/run/docker.sock")
	if got := ResolveSocket(context.Background(), RuntimeDocker, "docker"); got != "/Users/test/.orbstack/run/docker.sock" {
		t.Fatalf("expected DOCKER_HOST unix socket, got %q", got)
	}

	t.Setenv("DOCKER_HOST", "")
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/1000")
	if got := ResolveSocket(context.Background(), RuntimePodman, "/nonexistent-podman"); got != "/run/user/1000/podman/podman.sock" {
		t.Fatalf("expected rootless podman fallback socket, got %q", got)
	}
}

func TestValidatePodmanInfo(t *testing.T) {
	if err := validatePodmanInfo("linux true"); err != nil {
		t.Fatalf("expected valid podman info, got %v", err)
	}
	if err := validatePodmanInfo("linux false"); err == nil {
		t.Fatal("expected error when podman socket is inactive")
	}
	if err := validatePodmanInfo("windows true"); err == nil {
		t.Fatal("expected error for non-linux podman host")
	}
}
