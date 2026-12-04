package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

func TestCatalogDiffAndApplyCLI(t *testing.T) {
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatal(err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.Create("vanilla", catalog.Profile{
		ID:       "vanilla",
		Source:   "official",
		Revision: "v0.1.0",
		Env:      []byte("TYPE=PAPER\nVERSION=1.20.1\nMEMORY=2G\n"),
	}); err != nil {
		t.Fatal(err)
	}

	var diffOut bytes.Buffer
	if err := runCatalog(t.Context(), dir, []string{"diff"}, &diffOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diffOut.String(), "vanilla (official:vanilla") || !strings.Contains(diffOut.String(), "VERSION:") {
		t.Fatalf("unexpected catalog diff output:\n%s", diffOut.String())
	}

	var applyOut bytes.Buffer
	if err := runCatalog(t.Context(), dir, []string{"apply", "vanilla"}, &applyOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(applyOut.String(), "Backed up previous profile.env") || !strings.Contains(applyOut.String(), "Updated vanilla to official:vanilla") {
		t.Fatalf("unexpected catalog apply output:\n%s", applyOut.String())
	}

	backups, err := os.ReadDir(filepath.Join(dir, "servers", "vanilla", "backups"))
	if err != nil || len(backups) == 0 {
		t.Fatalf("expected profile backup file in backups dir, err=%v entries=%v", err, backups)
	}

	var afterDiff bytes.Buffer
	if err := runCatalog(t.Context(), dir, []string{"diff", "vanilla"}, &afterDiff); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(afterDiff.String(), "already up to date") {
		t.Fatalf("expected up-to-date message after apply, got:\n%s", afterDiff.String())
	}
}
