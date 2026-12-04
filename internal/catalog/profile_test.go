package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateEnvOfficialCatalog(t *testing.T) {
	cat, err := Open(t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range cat.List() {
		if _, err := ValidateEnv(p.Env); err != nil {
			t.Errorf("official profile %s failed ValidateEnv: %v", p.ID, err)
		}
	}
}

func TestRenderProfileAndErrors(t *testing.T) {
	raw, err := RenderProfile(ProfileSpec{
		Name:        "my-paper",
		Type:        "paper",
		Version:     "1.21.4",
		Memory:      "6g",
		JavaVersion: "java21",
		MaxPlayers:  30,
		Difficulty:  "hard",
		MOTD:        "Welcome #1",
		Extra:       []string{"VIEW_DISTANCE=12"},
	})
	if err != nil {
		t.Fatalf("RenderProfile failed: %v", err)
	}
	env, err := ValidateEnv(raw)
	if err != nil {
		t.Fatalf("ValidateEnv failed on rendered output: %v", err)
	}
	for k, want := range map[string]string{
		"SERVER_NAME":   "my-paper",
		"TYPE":          "PAPER",
		"VERSION":       "1.21.4",
		"MEMORY":        "6G",
		"JAVA_VERSION":  "java21",
		"ENABLE_RCON":   "true",
		"MAX_PLAYERS":   "30",
		"DIFFICULTY":    "hard",
		"MOTD":          "Welcome #1",
		"VIEW_DISTANCE": "12",
	} {
		if got := env[k]; got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}

	cfRaw, err := RenderProfile(ProfileSpec{
		Name:    "my-cf",
		Type:    "AUTO_CURSEFORGE",
		Version: "1.20.1",
		Memory:  "8G",
		Modpack: "https://www.curseforge.com/minecraft/modpacks/all-the-mods-9",
	})
	if err != nil {
		t.Fatalf("CurseForge RenderProfile failed: %v", err)
	}
	cfEnv, _ := ValidateEnv(cfRaw)
	if cfEnv["CF_PAGE_URL"] != "https://www.curseforge.com/minecraft/modpacks/all-the-mods-9" {
		t.Errorf("CF_PAGE_URL = %q", cfEnv["CF_PAGE_URL"])
	}

	mrRaw, err := RenderProfile(ProfileSpec{
		Name:    "my-mr",
		Type:    "MODRINTH",
		Version: "1.21.1",
		Memory:  "6G",
		Modpack: "cobbleverse",
	})
	if err != nil {
		t.Fatalf("Modrinth RenderProfile failed: %v", err)
	}
	mrEnv, _ := ValidateEnv(mrRaw)
	if mrEnv["MODRINTH_MODPACK"] != "cobbleverse" {
		t.Errorf("MODRINTH_MODPACK = %q", mrEnv["MODRINTH_MODPACK"])
	}

	errorCases := []struct {
		name string
		spec ProfileSpec
	}{
		{"invalid name", ProfileSpec{Name: "Bad_Name", Type: "PAPER", Version: "1.21.4", Memory: "4G"}},
		{"invalid memory", ProfileSpec{Name: "ok", Type: "PAPER", Version: "1.21.4", Memory: "4GB"}},
		{"zero memory", ProfileSpec{Name: "ok", Type: "PAPER", Version: "1.21.4", Memory: "0G"}},
		{"missing modpack for modrinth", ProfileSpec{Name: "ok", Type: "MODRINTH", Version: "1.21.1", Memory: "4G"}},
		{"invalid difficulty", ProfileSpec{Name: "ok", Type: "PAPER", Version: "1.21.4", Memory: "4G", Difficulty: "extreme"}},
		{"bad extra line", ProfileSpec{Name: "ok", Type: "PAPER", Version: "1.21.4", Memory: "4G", Extra: []string{"not-valid"}}},
	}
	for _, tc := range errorCases {
		if _, err := RenderProfile(tc.spec); err == nil {
			t.Errorf("RenderProfile(%s) succeeded, want error", tc.name)
		}
	}
}

func TestApplyOverridesAndWriteLocalProfile(t *testing.T) {
	base := []byte("# Base comment\nSERVER_NAME=vanilla\nTYPE=PAPER\nVERSION=1.21.1\nMEMORY=4G\n")
	updated, err := ApplyOverrides(base, map[string]string{
		"SERVER_NAME": "friends",
		"MEMORY":      "8G",
		"MOTD":        "Friends Server",
	}, []string{"PVP=false"})
	if err != nil {
		t.Fatalf("ApplyOverrides failed: %v", err)
	}
	if !strings.Contains(string(updated), "# Base comment") {
		t.Errorf("expected comment to be preserved:\n%s", updated)
	}
	env, err := ValidateEnv(updated)
	if err != nil {
		t.Fatalf("ValidateEnv failed: %v", err)
	}
	if env["SERVER_NAME"] != "friends" || env["MEMORY"] != "8G" || env["MOTD"] != "Friends Server" || env["PVP"] != "false" {
		t.Errorf("unexpected env after overrides: %+v", env)
	}

	ws := t.TempDir()
	path, err := WriteLocalProfile(ws, "friends", updated, false)
	if err != nil {
		t.Fatalf("WriteLocalProfile failed: %v", err)
	}
	if path != filepath.Join(ws, "profiles", "friends.env") {
		t.Errorf("unexpected saved path: %s", path)
	}
	if _, err := WriteLocalProfile(ws, "friends", updated, false); err == nil {
		t.Error("WriteLocalProfile without force overwrote existing file")
	}
	if _, err := WriteLocalProfile(ws, "friends", updated, true); err != nil {
		t.Errorf("WriteLocalProfile with force failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected profile file to exist: %v", err)
	}
}
