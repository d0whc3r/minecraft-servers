package standalone

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

func TestOfficialProfileUpdateDiffAndApplyWithBackups(t *testing.T) {
	ws := testWorkspace(t)
	cat, err := catalog.Open(ws.Dir(), "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}

	// Create an official server from an older/modified env so it differs from the embedded official profile.
	oldEnv := []byte("TYPE=PAPER\nVERSION=1.20.4\nMEMORY=2G\nCUSTOM_OLD_VAR=1\n")
	if err := ws.Create("vanilla", catalog.Profile{
		ID:       "vanilla",
		Source:   "official",
		Revision: "v0.9.0",
		Env:      oldEnv,
	}); err != nil {
		t.Fatal(err)
	}
	// Also create a custom local server — it must NOT be reported as an official update.
	if err := ws.Create("mycustom", catalog.Profile{
		ID:       "mycustom",
		Source:   "local",
		Revision: "sha256:abc",
		Env:      []byte("TYPE=PAPER\nVERSION=1.20.1\nMEMORY=4G\n"),
	}); err != nil {
		t.Fatal(err)
	}

	// Put world data in servers/vanilla/data so ApplyOfficialUpdate also creates a world archive backup.
	worldFile := filepath.Join(ws.Dir(), "servers", "vanilla", "data", "level.dat")
	if err := os.WriteFile(worldFile, []byte("world-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	updates, err := ws.CheckOfficialUpdates(cat)
	if err != nil {
		t.Fatal(err)
	}
	if len(updates) != 1 || updates[0].ServerName != "vanilla" {
		t.Fatalf("expected 1 official update for vanilla, got %+v", updates)
	}
	var sawVersion, sawRemoved bool
	for _, ch := range updates[0].Changes {
		if ch.Key == "VERSION" && ch.Kind == "changed" && ch.CurrentVal == "1.20.4" {
			sawVersion = true
		}
		if ch.Key == "CUSTOM_OLD_VAR" && ch.Kind == "removed" {
			sawRemoved = true
		}
	}
	if !sawVersion || !sawRemoved {
		t.Fatalf("expected VERSION changed and CUSTOM_OLD_VAR removed, got %+v", updates[0].Changes)
	}

	officialVanilla, err := cat.Resolve("official:vanilla")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	res, err := ws.ApplyOfficialUpdate(t.Context(), "vanilla", officialVanilla, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if res.ProfileBackup == "" || !strings.HasSuffix(res.ProfileBackup, ".env.bak") {
		t.Fatalf("expected profile.env backup filename, got %+v", res)
	}
	if res.WorldBackup == "" || !strings.HasSuffix(res.WorldBackup, ".tar.gz") {
		t.Fatalf("expected world backup archive, got %+v", res)
	}

	// Verify both backups exist on disk.
	bakDir := filepath.Join(ws.Dir(), "servers", "vanilla", "backups")
	if raw, err := os.ReadFile(filepath.Join(bakDir, res.ProfileBackup)); err != nil || string(raw) != string(oldEnv) {
		t.Fatalf("profile backup mismatch: err=%v content=%q", err, string(raw))
	}
	if _, err := os.Stat(filepath.Join(bakDir, res.WorldBackup)); err != nil {
		t.Fatalf("world backup missing: %v", err)
	}

	// After applying, CheckOfficialUpdates should report 0 updates.
	after, err := ws.CheckOfficialUpdates(cat)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 0 {
		t.Fatalf("expected 0 updates after apply, got %+v", after)
	}
}
