package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpgradeVerifiesChecksumAndReplacesBinary(t *testing.T) {
	binaryBytes := []byte("#!/bin/sh\necho v1.2.0\n")
	sum := sha256.Sum256(binaryBytes)
	sumHex := hex.EncodeToString(sum[:])
	asset := AssetName("linux", "amd64")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/d0whc3r/minecraft-servers/releases/latest":
			_, _ = w.Write([]byte(`{"tag_name":"v1.2.0"}`))
		case "/d0whc3r/minecraft-servers/releases/download/v1.2.0/SHA256SUMS":
			fmt.Fprintf(w, "%s  %s\n", sumHex, asset)
		case "/d0whc3r/minecraft-servers/releases/download/v1.2.0/" + asset:
			_, _ = w.Write(binaryBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "mcservers")
	if err := os.WriteFile(target, []byte("old-binary"), 0o755); err != nil {
		t.Fatalf("seed old binary: %v", err)
	}

	// Already up to date skips download.
	res, err := Run(context.Background(), Options{
		CurrentVersion:  "v1.2.0",
		GOOS:            "linux",
		GOARCH:          "amd64",
		ExecutablePath:  target,
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil || res.Updated || res.Tag != "v1.2.0" {
		t.Fatalf("expected no-op upgrade, got res=%+v err=%v", res, err)
	}

	// Older version upgrades atomically and verifies SHA-256.
	res, err = Run(context.Background(), Options{
		CurrentVersion:  "v1.1.0",
		GOOS:            "linux",
		GOARCH:          "amd64",
		ExecutablePath:  target,
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil || !res.Updated || res.Tag != "v1.2.0" {
		t.Fatalf("expected upgrade success, got res=%+v err=%v", res, err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != string(binaryBytes) {
		t.Fatalf("expected replaced binary, got %q err=%v", string(got), err)
	}
}

func TestUpgradeRejectsChecksumMismatch(t *testing.T) {
	asset := AssetName("linux", "amd64")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/d0whc3r/minecraft-servers/releases/download/v1.2.0/SHA256SUMS":
			fmt.Fprintf(w, "%s  %s\n", strings.Repeat("0", 64), asset)
		case "/d0whc3r/minecraft-servers/releases/download/v1.2.0/" + asset:
			_, _ = w.Write([]byte("tampered-binary"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "mcservers")
	if err := os.WriteFile(target, []byte("original"), 0o755); err != nil {
		t.Fatalf("seed binary: %v", err)
	}

	_, err := Run(context.Background(), Options{
		CurrentVersion:  "v1.1.0",
		TargetVersion:   "v1.2.0",
		GOOS:            "linux",
		GOARCH:          "amd64",
		ExecutablePath:  target,
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("expected SHA-256 mismatch error, got %v", err)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "original" {
		t.Fatalf("original binary was modified on checksum failure: %q", string(got))
	}
}
