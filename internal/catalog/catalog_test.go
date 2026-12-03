package catalog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/config/modpacks"
)

const sampleProfile = "TYPE=PAPER\nVERSION=1.21.1\nMEMORY=2G\n"

func TestBundledProfilesAndExportMatch(t *testing.T) {
	const revision = "v1.2.3-rc.1"
	available, err := Open(t.TempDir(), revision)
	if err != nil {
		t.Fatal(err)
	}
	var asset bytes.Buffer
	if err := Export(&asset, revision); err != nil {
		t.Fatal(err)
	}
	exported, err := decodeBundle(asset.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	entries, err := modpacks.Profiles.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(available.List()); got != len(entries) || len(exported.Profiles) != len(entries) {
		t.Fatalf("source count = %d, built-in = %d, export = %d", len(entries), got, len(exported.Profiles))
	}
	for _, entry := range entries {
		id := strings.TrimSuffix(entry.Name(), ".env")
		profile, err := available.Resolve("official:" + id)
		if err != nil {
			t.Fatal(err)
		}
		source, err := modpacks.Profiles.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if profile.Revision != revision || !bytes.Equal(profile.Env, source) || exported.Profiles[id] != string(source) {
			t.Errorf("release asset or embedded profile does not match %s from %s", id, revision)
		}
	}
}

func TestLocalProfilesKeepTheirSource(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "profiles", "vanilla.env")
	if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(sampleProfile), 0o600); err != nil {
		t.Fatal(err)
	}
	available, err := Open(workspace, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := available.Resolve("vanilla"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("unqualified duplicate error = %v", err)
	}
	local, err := available.Resolve("local:vanilla")
	if err != nil || local.Source != "local" || string(local.Env) != sampleProfile || !strings.HasPrefix(local.Revision, "sha256:") {
		t.Fatalf("local profile = %+v, error = %v", local, err)
	}
	official, err := available.Resolve("official:vanilla")
	if err != nil || official.Source != "official" || official.Revision != "dev" {
		t.Fatalf("official profile = %+v, error = %v", official, err)
	}
	for _, selector := range []string{"../vanilla", "local:CON", "alternate:vanilla", "official:missing"} {
		if _, err := available.Resolve(selector); err == nil {
			t.Errorf("Resolve(%q) succeeded for invalid or unknown selector", selector)
		}
	}
}

func TestParseEnvPreservesLiteralValues(t *testing.T) {
	raw := []byte("# example\r\nVERSION=1.21.1 # update notes\r\nMOTD=\"A # sign and \\\"quotes\\\"\"\r\nCF_API_KEY='$2a$10$example'\r\nLITERAL=$(echo hello)\r\nEMPTY= # unset key\r\n")
	env, err := ParseEnv(raw)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"VERSION": "1.21.1", "MOTD": `A # sign and "quotes"`, "CF_API_KEY": "$2a$10$example", "LITERAL": "$(echo hello)",
		"EMPTY": "",
	} {
		if got := env[key]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	for _, bad := range []string{"export TYPE=PAPER", "TYPE=PAPER\nTYPE=FORGE", "MOTD='missing quote", "MOTD=\"quoted\"extra", "TYPE=PA\x00PER"} {
		if _, err := ParseEnv([]byte(bad)); err == nil {
			t.Errorf("ParseEnv(%q) accepted invalid input", bad)
		}
	}
}
