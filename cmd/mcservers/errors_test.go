package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestFormatErrorIndentsDetailLines(t *testing.T) {
	err := errors.New("docker compose up: exit status 1\nport is already allocated\nhint: run mcservers doctor")
	var buf bytes.Buffer
	formatError(&buf, err, false)
	want := "error: docker compose up: exit status 1\n  port is already allocated\n  hint: run mcservers doctor\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestFormatErrorColorsOnlyWhenAsked(t *testing.T) {
	err := errors.New("boom\nhint: retry")
	var plain, colored bytes.Buffer
	formatError(&plain, err, false)
	formatError(&colored, err, true)
	if strings.Contains(plain.String(), "\x1b[") {
		t.Fatalf("plain output has ANSI codes: %q", plain.String())
	}
	if !strings.Contains(colored.String(), ansiRed+"error:"+ansiReset) ||
		!strings.Contains(colored.String(), ansiCyan+"hint: retry"+ansiReset) {
		t.Fatalf("colored output misses colors: %q", colored.String())
	}
}

func TestExitCodeUsage(t *testing.T) {
	for _, err := range []error{
		errors.New("usage: mcservers create NAME PROFILE"),
		errors.New(`unknown command "x" (see mcservers --help)`),
	} {
		if got := exitCode(err); got != exitUsage {
			t.Errorf("exitCode(%q) = %d, want %d", err, got, exitUsage)
		}
	}
	if got := exitCode(errors.New("server x not found")); got != exitFailure {
		t.Errorf("runtime error exit code = %d, want %d", got, exitFailure)
	}
}
