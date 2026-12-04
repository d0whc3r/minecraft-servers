package standalone

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	minecraftservers "github.com/d0whc3r/minecraft-servers"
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
	config := ws.DefaultsEnvPath()
	original, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	values, err := catalog.ParseEnv(original)
	if err != nil || values["EULA"] != "TRUE" || values["ONLINE_MODE"] != "true" || len(values["RCON_PASSWORD"]) != 48 {
		t.Fatal("expected accepted EULA, online mode, and generated RCON secret in defaults.env", err)
	}
	entries, err := os.ReadDir(filepath.Join(ws.dir, workspaceDir))
	if err != nil || len(entries) != 1 || entries[0].Name() != workspaceConfig {
		t.Fatalf("init must write only %s in %s, got %v (err %v)", workspaceConfig, workspaceDir, entries, err)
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
	original := []byte("TYPE=PAPER\nVERSION=1.21.1\nMEMORY=2G\n")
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
	profile.Env = []byte("TYPE=PAPER\nVERSION=1.21.2\nMEMORY=4G\n")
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
		env["MC_NETWORK_NAME"] != ws.settings.Project {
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
		"TYPE=AUTO_CURSEFORGE\nVERSION=1.21.1\nMEMORY=4G\nCF_MODPACK_ZIP=/data/pack.zip\n" +
			"CF_PAGE_URL=https://www.curseforge.com/minecraft/modpacks/demo\nCF_FILE_ID=42\n",
	)}
	if err := ws.Create("curse", profile); err != nil {
		t.Fatal(err)
	}
	err := ws.checkRequirements("curse")
	if err == nil || !strings.Contains(err.Error(), "client modpack zip") || strings.Contains(err.Error(), "server pack") ||
		!strings.Contains(err.Error(), "https://www.curseforge.com/minecraft/modpacks/demo/files/42") {
		t.Fatalf("expected missing client zip diagnostic with its download page, got %v", err)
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

func TestDefaultsEnvTemplate(t *testing.T) {
	ws := testWorkspace(t)
	raw, err := os.ReadFile(ws.DefaultsEnvPath())
	if err != nil {
		t.Fatalf("expected Init to create defaults.env: %v", err)
	}
	values, err := catalog.ParseEnv(raw)
	if err != nil {
		t.Fatalf("defaults.env must be valid dotenv: %v", err)
	}
	for _, key := range []string{"TZ", "MEMORY", "CF_API_KEY"} {
		if _, ok := values[key]; ok {
			t.Fatalf("optional default %s must stay commented out, got %v", key, values)
		}
		if !strings.Contains(string(raw), "#"+key+"=") {
			t.Fatalf("defaults.env must document optional %s", key)
		}
	}

	custom := []byte("EULA=TRUE\nRCON_PASSWORD=mine\n")
	if err := os.WriteFile(ws.DefaultsEnvPath(), custom, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Init(ws.dir); err != nil {
		t.Fatalf("re-init failed: %v", err)
	}
	after, err := os.ReadFile(ws.DefaultsEnvPath())
	if err != nil || !bytes.Equal(after, custom) {
		t.Fatalf("re-init overwrote defaults.env: got %q", string(after))
	}
}

func TestStartFailsWithoutDefaultsEnv(t *testing.T) {
	ws := testWorkspace(t)
	if err := ws.Create("paper", catalog.Profile{ID: "paper", Env: []byte("TYPE=PAPER\nVERSION=1.21.1\nMEMORY=2G\n")}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(ws.DefaultsEnvPath()); err != nil {
		t.Fatal(err)
	}
	err := ws.Start(t.Context(), "paper", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), defaultsEnv) || !strings.Contains(err.Error(), "mcservers init") {
		t.Fatalf("expected an error naming %s and mcservers init, got %v", defaultsEnv, err)
	}
	if _, statErr := os.Stat(ws.DefaultsEnvPath()); !os.IsNotExist(statErr) {
		t.Fatalf("Start must not recreate defaults.env, stat err = %v", statErr)
	}
}

func TestDefaultsEnvPrecedenceAndValidation(t *testing.T) {
	ws := testWorkspace(t)

	// Verify docker-compose.yml loads the workspace env file, then profile.env.
	envBlockStart := strings.Index(minecraftservers.ServerCompose, "env_file:")
	if envBlockStart < 0 {
		t.Fatal("docker-compose.yml missing env_file section")
	}
	envBlock := minecraftservers.ServerCompose[envBlockStart:]
	envIdx := strings.Index(envBlock, "${MC_ENV_FILE:-.env}")
	profileIdx := strings.Index(envBlock, "SERVER_CONFIG_FILE")
	if envIdx < 0 || profileIdx < 0 || envIdx > profileIdx {
		t.Fatalf("docker-compose.yml env_file order must be MC_ENV_FILE -> profile (got %d, %d)", envIdx, profileIdx)
	}

	defaults := []byte("EULA=TRUE\nJAVA_VERSION=java21\nCF_API_KEY=secret-from-defaults\nONLINE_MODE=false\nDOCKER_MEM_LIMIT=5g\n")
	if err := os.WriteFile(ws.DefaultsEnvPath(), defaults, 0o600); err != nil {
		t.Fatal(err)
	}

	// Server without JAVA_VERSION/ONLINE_MODE/DOCKER_MEM_LIMIT inherits defaults.env.
	inherited := catalog.Profile{ID: "curse", Env: []byte("TYPE=AUTO_CURSEFORGE\nVERSION=1.21.1\nMEMORY=4G\n")}
	if err := ws.Create("curse", inherited); err != nil {
		t.Fatal(err)
	}
	if err := ws.checkRequirements("curse"); err != nil {
		t.Fatalf("expected CF_API_KEY from defaults.env to satisfy AUTO_CURSEFORGE: %v", err)
	}
	env, err := ws.serverEnv("curse")
	if err != nil {
		t.Fatal(err)
	}
	if env["MC_ENV_FILE"] != ws.DefaultsEnvPath() {
		t.Fatalf("MC_ENV_FILE = %q, want %q", env["MC_ENV_FILE"], ws.DefaultsEnvPath())
	}
	if env["JAVA_VERSION"] != "java21" || env["DOCKER_MEM_LIMIT"] != "5g" {
		t.Fatalf("expected defaults.env fallback for JAVA_VERSION and DOCKER_MEM_LIMIT, got %+v", env)
	}

	// Non-loopback check sees ONLINE_MODE=false from defaults.env when profile omits it.
	lanWS := ws
	lanWS.settings.BindAddress = "0.0.0.0"
	if err := lanWS.checkRequirements("curse"); err == nil || !strings.Contains(err.Error(), "ONLINE_MODE=true") {
		t.Fatalf("expected defaults.env ONLINE_MODE=false to apply on non-loopback, got %v", err)
	}

	// Server defining its own JAVA_VERSION, DOCKER_MEM_LIMIT, and ONLINE_MODE overrides defaults.env.
	overridden := catalog.Profile{ID: "custom", Env: []byte(
		"TYPE=PAPER\nVERSION=1.21.4\nMEMORY=2G\nJAVA_VERSION=java17\nDOCKER_MEM_LIMIT=3g\nONLINE_MODE=true\n",
	)}
	if err := ws.Create("custom", overridden); err != nil {
		t.Fatal(err)
	}
	if err := lanWS.checkRequirements("custom"); err != nil {
		t.Fatalf("expected profile ONLINE_MODE=true to override defaults.env: %v", err)
	}
	customEnv, err := ws.serverEnv("custom")
	if err != nil {
		t.Fatal(err)
	}
	if customEnv["JAVA_VERSION"] != "java17" || customEnv["DOCKER_MEM_LIMIT"] != "3g" {
		t.Fatalf("expected profile.env to override defaults.env, got JAVA_VERSION=%q DOCKER_MEM_LIMIT=%q",
			customEnv["JAVA_VERSION"], customEnv["DOCKER_MEM_LIMIT"])
	}

	// Malformed defaults.env returns a clear parse error instead of silently falling back.
	if err := os.WriteFile(ws.DefaultsEnvPath(), []byte("BROKEN LINE WITHOUT EQUALS\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.serverEnv("custom"); err == nil || !strings.Contains(err.Error(), defaultsEnv) {
		t.Fatalf("expected parse error mentioning %s from serverEnv, got %v", defaultsEnv, err)
	}
	if err := ws.checkRequirements("custom"); err == nil || !strings.Contains(err.Error(), defaultsEnv) {
		t.Fatalf("expected parse error mentioning %s from checkRequirements, got %v", defaultsEnv, err)
	}
}
