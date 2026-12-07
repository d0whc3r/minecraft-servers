package standalone

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

func TestBackupDataSizeAndChecksumVerification(t *testing.T) {
	ws := testWorkspace(t)
	prof := catalog.Profile{
		ID:       "vanilla",
		Source:   "official",
		Revision: "v1.0.0",
		Env:      []byte("TYPE=VANILLA\nVERSION=1.21.4\nMEMORY=2G\n"),
	}
	if err := ws.Create("survival", prof); err != nil {
		t.Fatal(err)
	}
	dataDir := filepath.Join(ws.Dir(), "servers", "survival", "data")
	payload := bytes.Repeat([]byte("chunk"), 256)
	if err := os.WriteFile(filepath.Join(dataDir, "level.dat"), payload, 0o600); err != nil {
		t.Fatal(err)
	}

	size, err := ws.ServerDataSize("survival")
	if err != nil {
		t.Fatalf("ServerDataSize: %v", err)
	}
	if size != int64(len(payload)) {
		t.Fatalf("expected data size %d, got %d", len(payload), size)
	}
	if got := FormatBytes(size); got != "1.2 KiB" {
		t.Fatalf("FormatBytes(%d) = %q, want 1.2 KiB", size, got)
	}

	var out bytes.Buffer
	info, err := ws.Backup(context.Background(), "survival", &out)
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if !info.HasChecksum || info.SizeBytes == 0 {
		t.Fatalf("unexpected backup info: %+v", info)
	}

	status, err := ws.VerifyBackupChecksum("survival", info.File)
	if err != nil || status != ChecksumValid {
		t.Fatalf("VerifyBackupChecksum(valid) = (%q, %v), want (%q, nil)", status, err, ChecksumValid)
	}

	// Corrupt the sidecar checksum and verify both VerifyBackupChecksum and RestoreBackup fail.
	sumPath := info.Path + ".sha256"
	if err := os.WriteFile(sumPath, []byte(strings.Repeat("0", 64)+"  "+info.File+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	status, err = ws.VerifyBackupChecksum("survival", info.File)
	if err == nil || status != ChecksumMismatch {
		t.Fatalf("VerifyBackupChecksum(corrupt) = (%q, %v), want mismatch error", status, err)
	}

	// Modify world data and ensure RestoreBackup refuses to overwrite when checksum fails.
	if err := os.WriteFile(filepath.Join(dataDir, "level.dat"), []byte("newer-world"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ws.RestoreBackup(context.Background(), "survival", info.File, &out); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error on restore, got %v", err)
	}
	gotData, err := os.ReadFile(filepath.Join(dataDir, "level.dat"))
	if err != nil || string(gotData) != "newer-world" {
		t.Fatalf("failed restore should not modify data/, got %q (err %v)", string(gotData), err)
	}

	// Remove .sha256 sidecar: VerifyBackupChecksum reports missing (no error) and restore succeeds.
	if err := os.Remove(sumPath); err != nil {
		t.Fatal(err)
	}
	status, err = ws.VerifyBackupChecksum("survival", info.File)
	if err != nil || status != ChecksumMissing {
		t.Fatalf("VerifyBackupChecksum(missing) = (%q, %v), want (%q, nil)", status, err, ChecksumMissing)
	}
}

func TestRestoreBackupReplacesWorldData(t *testing.T) {
	ws := testWorkspace(t)
	prof := catalog.Profile{
		ID:       "paper",
		Source:   "local",
		Revision: "r1",
		Env:      []byte("TYPE=PAPER\nVERSION=1.21.4\nMEMORY=2G\n"),
	}
	if err := ws.Create("creative", prof); err != nil {
		t.Fatal(err)
	}
	dataDir := filepath.Join(ws.Dir(), "servers", "creative", "data")
	if err := os.WriteFile(filepath.Join(dataDir, "world.txt"), []byte("original-state"), 0o600); err != nil {
		t.Fatal(err)
	}

	info, err := ws.Backup(context.Background(), "creative", nil)
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dataDir, "world.txt"), []byte("mutated-state"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "extra.txt"), []byte("should-disappear"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := ws.RestoreBackup(context.Background(), "creative", info.File, &out); err != nil {
		t.Fatalf("RestoreBackup: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dataDir, "world.txt"))
	if err != nil || string(got) != "original-state" {
		t.Fatalf("restored world.txt = %q (err %v), want original-state", string(got), err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "extra.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected extra.txt to be removed on restore, stat err = %v", err)
	}
}
