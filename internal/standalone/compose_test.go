package standalone

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestComposeErrorIncludesOutputTail(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shims are Unix-only")
	}
	t.Cleanup(func() { _ = SetRuntime("auto") })
	dir := t.TempDir()
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ]; then echo 'Docker version 28.0.1'; exit 0; fi\n" +
		"cat > /dev/null\n" +
		"echo 'pulling image'\n" +
		"echo 'Error response from daemon: port is already allocated' >&2\n" +
		"exit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+"/bin:/usr/bin")
	if err := SetRuntime("docker"); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	w := Workspace{dir: t.TempDir()}
	err := w.compose(context.Background(), "services: {}\n", "proj", nil, &out, "up", "-d")
	if err == nil {
		t.Fatal("expected an error")
	}
	msg := err.Error()
	for _, want := range []string{
		"docker compose up: exit status 1",
		"port is already allocated",
		"hint: run mcservers doctor",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not contain %q", msg, want)
		}
	}
	if !strings.Contains(out.String(), "pulling image") {
		t.Errorf("caller output lost the compose output: %q", out.String())
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Error("error no longer wraps *exec.ExitError")
	}
}

func TestTailWriterKeepsLastBytesAndLines(t *testing.T) {
	tail := &tailWriter{max: 16}
	_, _ = tail.Write([]byte("0123456789"))
	_, _ = tail.Write([]byte("abcdefghij"))
	if got := string(tail.buf); got != "456789abcdefghij" {
		t.Fatalf("buf = %q", got)
	}

	tail = &tailWriter{max: 1024}
	_, _ = tail.Write([]byte("a\nb\nc\nd\n"))
	if got := tail.lastLines(2); got != "c\nd" {
		t.Fatalf("lastLines = %q", got)
	}
}
