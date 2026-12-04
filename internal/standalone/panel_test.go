package standalone

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPanelEnvDefaultsAndValidation(t *testing.T) {
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}

	env, resolved, err := ws.panelEnv(PanelOptions{PublicView: true})
	if err != nil {
		t.Fatalf("panelEnv defaults: %v", err)
	}
	if resolved.Port != DefaultPanelPort || resolved.BindAddress != "127.0.0.1" || resolved.Image != DefaultPanelImage {
		t.Fatalf("unexpected resolved defaults: %+v", resolved)
	}
	if env["PANEL_PORT"] != "3777" || env["PANEL_BIND_PREFIX"] != "127.0.0.1:" {
		t.Fatalf("unexpected bind/port env: %+v", env)
	}
	if env["PANEL_DATA_DIR"] != filepath.Join(ws.Dir(), ".mcservers", "panel-data") {
		t.Fatalf("unexpected panel data dir: %s", env["PANEL_DATA_DIR"])
	}
	if !strings.HasSuffix(env["PANEL_CONTAINER_NAME"], "-panel") {
		t.Fatalf("unexpected panel container name: %s", env["PANEL_CONTAINER_NAME"])
	}

	// Error cases: invalid port and invalid bind IP.
	if _, _, err := ws.panelEnv(PanelOptions{Port: 70000}); err == nil {
		t.Fatal("expected error for port > 65535")
	}
	if _, _, err := ws.panelEnv(PanelOptions{BindAddress: "not-an-ip"}); err == nil {
		t.Fatal("expected error for invalid bind address")
	}
}
