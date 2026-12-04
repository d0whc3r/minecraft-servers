package standalone

import (
	"context"
	"errors"
	"testing"
)

func TestRuntimeSelectionAndLookup(t *testing.T) {
	t.Cleanup(func() { _ = SetRuntime("auto") })

	if _, err := ParseRuntime("nerdctl"); err == nil {
		t.Fatal("expected error for unsupported runtime")
	}

	// Auto prefers docker when both exist, falls back to podman when only podman exists.
	rt, bin, err := resolveRuntimeWithLookup(func(name string) (string, error) {
		if name == "podman" {
			return "/usr/bin/podman", nil
		}
		return "", errors.New("not found")
	})
	if err != nil || rt != RuntimePodman || bin != "/usr/bin/podman" {
		t.Fatalf("expected podman fallback, got rt=%q bin=%q err=%v", rt, bin, err)
	}

	// Explicit override forces podman even when docker exists.
	if err := SetRuntime("podman"); err != nil {
		t.Fatalf("set runtime: %v", err)
	}
	rt, bin, err = resolveRuntimeWithLookup(func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	})
	if err != nil || rt != RuntimePodman || bin != "/usr/bin/podman" {
		t.Fatalf("expected forced podman, got rt=%q bin=%q err=%v", rt, bin, err)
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
