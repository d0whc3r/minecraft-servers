package standalone

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

func testWorkspace(t *testing.T) Workspace {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Minecraft Servers")
	if err := Init(dir); err != nil {
		t.Fatal(err)
	}
	ws, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return ws
}

func TestInitKeepsSettingsAndSecrets(t *testing.T) {
	ws := testWorkspace(t)
	config := filepath.Join(ws.dir, workspaceDir, sharedEnv)
	original, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	values, err := catalog.ParseEnv(original)
	if err != nil || values["EULA"] != "TRUE" || len(values["RCON_PASSWORD"]) != 48 {
		t.Fatal("expected accepted EULA and generated RCON secret", err)
	}
	if ws.settings.BindAddress != localAddress || ws.settings.Port != defaultPort {
		t.Fatalf("unsafe or unexpected default router settings: %+v", ws.settings)
	}
	if err := Init(ws.dir); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(config)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatal("reinitialization changed existing configuration", err)
	}
}

func TestCreateFreezesProfileAndProtectsWorld(t *testing.T) {
	ws := testWorkspace(t)
	original := []byte("TYPE=PAPER\nVERSION=1.21.1\nMEMORY=2G\nRCON_PORT=26567\n")
	profile := catalog.Profile{ID: "paper", Source: "local", Revision: "first", Env: original}
	if err := ws.Create("survival", profile); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(ws.dir, "servers", "survival")
	raw, err := os.ReadFile(filepath.Join(dir, provenanceFile))
	if err != nil {
		t.Fatal(err)
	}
	var metadata provenance
	if err := json.Unmarshal(raw, &metadata); err != nil || metadata != (provenance{
		ID: "paper", Source: "local", Revision: "first",
	}) {
		t.Fatalf("unexpected metadata: %+v, %v", metadata, err)
	}
	world := filepath.Join(dir, "data", "world.dat")
	if err := os.WriteFile(world, []byte("saved world"), 0o600); err != nil {
		t.Fatal(err)
	}
	profile.Env = []byte("TYPE=PAPER\nVERSION=1.21.2\nMEMORY=4G\nRCON_PORT=26568\n")
	if err := ws.Create("survival", profile); err == nil {
		t.Fatal("expected to reject overwriting an instance")
	}
	saved, err := os.ReadFile(filepath.Join(dir, profileFile))
	if err != nil || !bytes.Equal(saved, original) {
		t.Fatal("instance lost its frozen profile", err)
	}
	data, err := os.ReadFile(world)
	if err != nil || string(data) != "saved world" {
		t.Fatal("instance lost its saved world", err)
	}
	env, err := ws.serverEnv("survival")
	if err != nil {
		t.Fatal(err)
	}
	if env["SERVER_DATA_DIR"] != filepath.Join(dir, "data") || env["DOCKER_MEM_LIMIT"] != "3020M" ||
		env["RCON_HOST_PORT"] != "0" || env["MC_NETWORK_NAME"] != ws.settings.Project {
		t.Fatal("Compose did not use independent workspace paths, limits, and network")
	}
}

func TestRejectsInvalidProfileAndNames(t *testing.T) {
	ws := testWorkspace(t)
	for _, name := range []string{"../outside", "con", "-invalid"} {
		if err := ws.Create(name, catalog.Profile{}); err == nil || !strings.Contains(err.Error(), "invalid server name") {
			t.Errorf("unexpected result for %q: %v", name, err)
		}
	}
	profile := catalog.Profile{ID: "bad", Env: []byte("TYPE=PAPER\nVERSION=1.21.1\nMEMORY=20MB\n")}
	if err := ws.Create("bad", profile); err == nil || !strings.Contains(err.Error(), "MEMORY") {
		t.Fatalf("expected invalid memory error, got %v", err)
	}
}

func TestChecksLocalPackAndInternetAuthentication(t *testing.T) {
	ws := testWorkspace(t)
	profile := catalog.Profile{ID: "forge", Env: []byte(
		"TYPE=FORGE\nVERSION=1.21.1\nMEMORY=2G\nGENERIC_PACK=/mods/server.zip\nONLINE_MODE=false\n",
	)}
	if err := ws.Create("local-forge", profile); err != nil {
		t.Fatal(err)
	}
	if err := ws.checkRequirements("local-forge"); err == nil || !strings.Contains(err.Error(), "server.zip") {
		t.Fatalf("expected missing ZIP diagnostic, got %v", err)
	}
	pack := filepath.Join(ws.dir, "servers", "local-forge", "mods", "server.zip")
	if err := os.WriteFile(pack, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ws.checkRequirements("local-forge"); err != nil {
		t.Fatal(err)
	}
	ws.settings.BindAddress = "0.0.0.0"
	if err := ws.checkRequirements("local-forge"); err == nil || !strings.Contains(err.Error(), "ONLINE_MODE=true") {
		t.Fatalf("expected to block LAN access without authentication, got %v", err)
	}
}

func TestCurseForgeLocalPackStillRequiresKey(t *testing.T) {
	ws := testWorkspace(t)
	profile := catalog.Profile{ID: "curse", Env: []byte(
		"TYPE=AUTO_CURSEFORGE\nVERSION=1.21.1\nMEMORY=4G\nCF_MODPACK_ZIP=/data/pack.zip\n",
	)}
	if err := ws.Create("curse", profile); err != nil {
		t.Fatal(err)
	}
	if err := ws.checkRequirements("curse"); err == nil || !strings.Contains(err.Error(), "pack.zip") {
		t.Fatalf("expected missing ZIP diagnostic, got %v", err)
	}
	pack := filepath.Join(ws.dir, "servers", "curse", "data", "pack.zip")
	if err := os.WriteFile(pack, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ws.checkRequirements("curse"); err == nil || !strings.Contains(err.Error(), "CF_API_KEY") {
		t.Fatalf("expected missing API key diagnostic, got %v", err)
	}
}

func TestValidateEngine(t *testing.T) {
	for _, tc := range []struct {
		info string
		want string
	}{
		{info: "linux 28.0.0"},
		{info: "linux 29.0.0-desktop.1"},
		{info: "linux 27.5.1", want: "Engine 28 or newer"},
		{info: "windows 29.0.0", want: "Linux containers"},
		{info: "linux development", want: "cannot determine Docker Engine version"},
		{info: "linux", want: "cannot determine Docker server platform and version"},
	} {
		t.Run(tc.info, func(t *testing.T) {
			err := validateEngine(tc.info)
			if tc.want == "" && err != nil {
				t.Fatal(err)
			}
			if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestDeleteReadOnlyFiles(t *testing.T) {
	ws := testWorkspace(t)
	profile := catalog.Profile{ID: "vanilla", Source: "official", Env: []byte("TYPE=PAPER\nVERSION=1.21.4\nMEMORY=2G\n")}
	if err := ws.Create("vanilla", profile); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(ws.dir, "servers", "vanilla", "data", "locked")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	lockedFile := filepath.Join(nested, "world.dat")
	if err := os.WriteFile(lockedFile, []byte("world"), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(nested, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(nested, 0o700)
	})

	if err := ws.Delete(t.Context(), "vanilla"); err != nil {
		t.Fatalf("Delete failed on read-only data dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ws.dir, "servers", "vanilla")); !os.IsNotExist(err) {
		t.Fatalf("expected server directory to be removed, stat err = %v", err)
	}
}
