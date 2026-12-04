package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileCLIWorkflow(t *testing.T) {
	ws := t.TempDir()
	ctx := context.Background()

	// 1. Create a profile using flags.
	var out, errOut bytes.Buffer
	if err := runWithInput(ctx, []string{
		"--dir", ws, "profile", "init", "my-paper",
		"--type", "PAPER", "--version", "1.21.4", "--memory", "6G",
		"--difficulty", "hard", "--max-players", "25", "--extra", "VIEW_DISTANCE=12",
	}, strings.NewReader(""), &out, &errOut); err != nil {
		t.Fatalf("profile init flags failed: %v (stderr: %s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "mcservers create my-paper local:my-paper") {
		t.Errorf("expected next-steps guidance, got:\n%s", out.String())
	}

	// Refuses to overwrite without --force.
	out.Reset()
	if err := runWithInput(ctx, []string{
		"--dir", ws, "profile", "init", "my-paper", "--type", "PAPER", "--memory", "4G",
	}, strings.NewReader(""), &out, &errOut); err == nil {
		t.Fatal("expected error overwriting existing profile without --force")
	}

	// 2. Clone an official profile with overrides.
	out.Reset()
	if err := runWithInput(ctx, []string{
		"--dir", ws, "profile", "init", "my-vanilla",
		"--from", "official:vanilla", "--memory", "8G", "--motd", "Custom Vanilla",
	}, strings.NewReader(""), &out, &errOut); err != nil {
		t.Fatalf("profile init --from failed: %v", err)
	}

	// 3. Interactive wizard via stdin.
	out.Reset()
	interactiveInput := strings.Join([]string{
		"wiz-fabric", // name
		"FABRIC",     // type
		"1.21.1",     // version
		"6G",         // memory
		"java21",     // java
		"normal",     // difficulty
		"15",         // max players
		"Wizard!",    // motd
	}, "\n") + "\n"
	if err := runWithInput(ctx, []string{"--dir", ws, "profile", "init"}, strings.NewReader(interactiveInput), &out, &errOut); err != nil {
		t.Fatalf("interactive profile init failed: %v", err)
	}

	// 4. Validate local file, catalog reference, and error cases.
	out.Reset()
	if err := runWithInput(ctx, []string{
		"--dir", ws, "profile", "validate", filepath.Join(ws, "profiles", "wiz-fabric.env"),
	}, strings.NewReader(""), &out, &errOut); err != nil {
		t.Fatalf("profile validate file failed: %v", err)
	}
	if !strings.Contains(out.String(), "TYPE=FABRIC") || !strings.Contains(out.String(), "MEMORY=6G") {
		t.Errorf("unexpected validate output: %s", out.String())
	}

	out.Reset()
	if err := runWithInput(ctx, []string{
		"--dir", ws, "profile", "validate", "local:my-vanilla",
	}, strings.NewReader(""), &out, &errOut); err != nil {
		t.Fatalf("profile validate local:my-vanilla failed: %v", err)
	}

	badFile := filepath.Join(ws, "broken.env")
	if err := os.WriteFile(badFile, []byte("TYPE=PAPER\nMEMORY=4G\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runWithInput(ctx, []string{"--dir", ws, "profile", "validate", badFile}, strings.NewReader(""), &out, &errOut); err == nil {
		t.Fatal("expected profile validate to fail when VERSION is missing")
	}

	// 5. Show official and local profiles.
	out.Reset()
	if err := runWithInput(ctx, []string{"--dir", ws, "profile", "show", "local:my-vanilla"}, strings.NewReader(""), &out, &errOut); err != nil {
		t.Fatalf("profile show failed: %v", err)
	}
	if !strings.Contains(out.String(), "MEMORY=8G") || !strings.Contains(out.String(), `MOTD="Custom Vanilla"`) {
		t.Errorf("unexpected profile show output:\n%s", out.String())
	}
}
