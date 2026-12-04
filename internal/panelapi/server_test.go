package panelapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

func newTestServer(t *testing.T) (*Server, standalone.Workspace) {
	t.Helper()
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	srv, err := New(Config{
		Workspace:      ws,
		Version:        "v1.0.0-test",
		Token:          "secret-test-token",
		AllowedOrigins: []string{DefaultCORSOrigin},
		statesFn: func(context.Context) (map[string]standalone.ContainerInfo, error) {
			return map[string]standalone.ContainerInfo{}, nil
		},
		statsFn: func(context.Context) (map[string]standalone.ResourceStats, error) {
			return map[string]standalone.ResourceStats{}, nil
		},
	})
	if err != nil {
		t.Fatalf("new panelapi server: %v", err)
	}
	return srv, ws
}

func TestCORSAndPrivateNetworkPreflight(t *testing.T) {
	srv, _ := newTestServer(t)

	req := httptest.NewRequest(http.MethodOptions, "/api/status", nil)
	req.Header.Set("Origin", DefaultCORSOrigin)
	req.Header.Set("Access-Control-Request-Private-Network", "true")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != DefaultCORSOrigin {
		t.Fatalf("expected ACAO %q, got %q", DefaultCORSOrigin, got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Private-Network"); got != "true" {
		t.Fatalf("expected PNA header true, got %q", got)
	}

	// Disallowed origin gets no ACAO header.
	bad := httptest.NewRequest(http.MethodOptions, "/api/status", nil)
	bad.Header.Set("Origin", "https://evil.example")
	badRec := httptest.NewRecorder()
	srv.ServeHTTP(badRec, bad)
	if got := badRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected empty ACAO for disallowed origin, got %q", got)
	}
}

func TestBearerAuthGuard(t *testing.T) {
	srv, _ := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// /api/auth/me reports authed=false without token.
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meRec := httptest.NewRecorder()
	srv.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK || !strings.Contains(meRec.Body.String(), `"authed":false`) {
		t.Fatalf("unexpected /api/auth/me response: %d %s", meRec.Code, meRec.Body.String())
	}

	// Login with valid token succeeds.
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"password":"secret-test-token"}`))
	loginRec := httptest.NewRecorder()
	srv.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK || !strings.Contains(loginRec.Body.String(), `"ok":true`) {
		t.Fatalf("unexpected login response: %d %s", loginRec.Code, loginRec.Body.String())
	}
}

func TestCreateStatusConfigBackupRestoreAndDelete(t *testing.T) {
	srv, ws := newTestServer(t)

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer secret-test-token")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// Create server.
	rec := do(http.MethodPost, "/api/servers", `{"name":"survival","type":"VANILLA","version":"1.21.4","memory":"4G","motd":"Hello"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 create, got %d: %s", rec.Code, rec.Body.String())
	}

	// Status includes created server.
	rec = do(http.MethodGet, "/api/status", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 status, got %d: %s", rec.Code, rec.Body.String())
	}
	var statusResp struct {
		Servers []struct {
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"servers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if len(statusResp.Servers) != 1 || statusResp.Servers[0].Name != "survival" || statusResp.Servers[0].State != "missing" {
		t.Fatalf("unexpected status: %+v", statusResp.Servers)
	}

	// Config masks secrets.
	rec = do(http.MethodGet, "/api/config/survival", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"platform":"VANILLA"`) {
		t.Fatalf("unexpected config: %d %s", rec.Code, rec.Body.String())
	}

	// Seed world data, run backup, list, download, and restore.
	worldFile := filepath.Join(ws.Dir(), "servers", "survival", "data", "level.dat")
	if err := os.WriteFile(worldFile, []byte("world-v1"), 0o600); err != nil {
		t.Fatalf("write world: %v", err)
	}
	rec = do(http.MethodPost, "/api/action/survival/backup", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 backup, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = do(http.MethodGet, "/api/backups/survival", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 list backups, got %d", rec.Code)
	}
	var backupsResp struct {
		Files []struct {
			File string `json:"file"`
		} `json:"files"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &backupsResp); err != nil || len(backupsResp.Files) != 1 {
		t.Fatalf("unexpected backups list: %v %s", err, rec.Body.String())
	}
	archiveName := backupsResp.Files[0].File

	// Download backup archive.
	dlRec := do(http.MethodGet, "/api/backups/survival/file?name="+archiveName, "")
	if dlRec.Code != http.StatusOK || dlRec.Body.Len() == 0 {
		t.Fatalf("expected non-empty backup download, got %d (%d bytes)", dlRec.Code, dlRec.Body.Len())
	}

	// Overwrite world and restore backup.
	if err := os.WriteFile(worldFile, []byte("corrupted"), 0o600); err != nil {
		t.Fatalf("overwrite world: %v", err)
	}
	rec = do(http.MethodPost, "/api/backups/survival/restore", `{"file":"`+archiveName+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 restore, got %d: %s", rec.Code, rec.Body.String())
	}
	restored, err := os.ReadFile(worldFile)
	if err != nil || !bytes.Equal(restored, []byte("world-v1")) {
		t.Fatalf("expected restored world-v1, got %q (err=%v)", string(restored), err)
	}

	// Invalid RCON command (leading slash) rejected with 400.
	rec = do(http.MethodPost, "/api/rcon/survival", `{"command":"/list"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for leading slash RCON, got %d", rec.Code)
	}

	// Delete server.
	rec = do(http.MethodDelete, "/api/servers/survival", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 delete, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleSystemPodman(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shims are Unix-only")
	}
	t.Cleanup(func() { _ = standalone.SetRuntime("auto") })
	t.Setenv("MCSERVERS_RUNTIME", "")

	dir := t.TempDir()
	podmanScript := `#!/bin/sh
if [ "$1" = "version" ] && [ "$2" = "--format" ] && [ "$3" = "{{.Client.Version}}" ]; then
  echo "5.4.0"
  exit 0
fi
echo "Error: unexpected podman args: $*" >&2
exit 125
`
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(podmanScript), 0o755); err != nil {
		t.Fatalf("write fake podman: %v", err)
	}
	t.Setenv("PATH", dir)

	srv, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/system", nil)
	req.Header.Set("Authorization", "Bearer secret-test-token")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 /api/system, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Runtime       string  `json:"runtime"`
		DockerVersion *string `json:"dockerVersion"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode /api/system: %v", err)
	}
	if resp.Runtime != "podman" {
		t.Fatalf("expected runtime podman, got %q", resp.Runtime)
	}
	if resp.DockerVersion == nil || *resp.DockerVersion != "5.4.0" {
		t.Fatalf("expected dockerVersion 5.4.0, got %v", resp.DockerVersion)
	}
}
