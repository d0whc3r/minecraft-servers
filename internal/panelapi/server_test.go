package panelapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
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

func TestPublicOverviewAndAuthEndpoints(t *testing.T) {
	srv, _ := newTestServer(t)

	// Overview status works without a Bearer token.
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for public /api/status without token, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"servers":[]`) {
		t.Fatalf("expected servers list in /api/status response, got: %s", rec.Body.String())
	}

	// /api/auth/me reports authed=false and publicView=true without token.
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meRec := httptest.NewRecorder()
	srv.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK || !strings.Contains(meRec.Body.String(), `"authed":false`) || !strings.Contains(meRec.Body.String(), `"publicView":true`) {
		t.Fatalf("unexpected unauthenticated /api/auth/me response: %d %s", meRec.Code, meRec.Body.String())
	}

	// /api/auth/me reports authed=true and publicView=true with a valid token.
	authedMeReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	authedMeReq.Header.Set("Authorization", "Bearer secret-test-token")
	authedMeRec := httptest.NewRecorder()
	srv.ServeHTTP(authedMeRec, authedMeReq)
	if authedMeRec.Code != http.StatusOK || !strings.Contains(authedMeRec.Body.String(), `"authed":true`) || !strings.Contains(authedMeRec.Body.String(), `"publicView":true`) {
		t.Fatalf("unexpected authenticated /api/auth/me response: %d %s", authedMeRec.Code, authedMeRec.Body.String())
	}

	// Login with valid token succeeds and reports publicView=true.
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"password":"secret-test-token"}`))
	loginRec := httptest.NewRecorder()
	srv.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK || !strings.Contains(loginRec.Body.String(), `"ok":true`) || !strings.Contains(loginRec.Body.String(), `"publicView":true`) {
		t.Fatalf("unexpected login response: %d %s", loginRec.Code, loginRec.Body.String())
	}

	// Logout reports publicView=true.
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutRec := httptest.NewRecorder()
	srv.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK || !strings.Contains(logoutRec.Body.String(), `"publicView":true`) {
		t.Fatalf("unexpected logout response: %d %s", logoutRec.Code, logoutRec.Body.String())
	}
}

func TestAdminEndpointsRequireAuth(t *testing.T) {
	srv, _ := newTestServer(t)

	adminRoutes := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/system", ""},
		{http.MethodGet, "/api/servers", ""},
		{http.MethodPost, "/api/servers", `{"name":"survival","type":"VANILLA"}`},
		{http.MethodDelete, "/api/servers/survival", ""},
		{http.MethodPost, "/api/action/survival/start", `{}`},
		{http.MethodGet, "/api/backups/survival", ""},
		{http.MethodGet, "/api/backups/survival/file?name=backup.tar.gz", ""},
		{http.MethodPost, "/api/backups/survival/restore", `{"file":"backup.tar.gz"}`},
		{http.MethodGet, "/api/config/survival", ""},
		{http.MethodGet, "/api/logs/survival/tail", ""},
		{http.MethodGet, "/api/logs/survival/stream", ""},
		{http.MethodPost, "/api/rcon/survival", `{"command":"list"}`},
	}

	for _, tc := range adminRoutes {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401 without token for %s %s, got %d: %s", tc.method, tc.path, rec.Code, rec.Body.String())
			}

			wrongTokenReq := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			wrongTokenReq.Header.Set("Authorization", "Bearer wrong-token")
			wrongTokenRec := httptest.NewRecorder()
			srv.ServeHTTP(wrongTokenRec, wrongTokenReq)
			if wrongTokenRec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401 with wrong token for %s %s, got %d: %s", tc.method, tc.path, wrongTokenRec.Code, wrongTokenRec.Body.String())
			}
		})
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

func TestLoginRateLimit(t *testing.T) {
	srv, _ := newTestServer(t)

	postLogin := func(ip, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"token":"`+token+`"}`))
		req.Header.Set("CF-Connecting-IP", ip)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// First 5 failures return 401; the 6th is rate-limited with 429.
	for i := range loginMaxFailures {
		rec := postLogin("203.0.113.10", "wrong-token")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected 401, got %d", i+1, rec.Code)
		}
	}
	blocked := postLogin("203.0.113.10", "secret-test-token")
	if blocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after repeated failures, got %d: %s", blocked.Code, blocked.Body.String())
	}

	// A different client IP is unaffected, and a successful login clears its failure count.
	for range loginMaxFailures - 1 {
		if rec := postLogin("203.0.113.11", "wrong-token"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for second IP, got %d", rec.Code)
		}
	}
	ok := postLogin("203.0.113.11", "secret-test-token")
	if ok.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid token on non-limited IP, got %d", ok.Code)
	}
	// After clearing, another wrong attempt is 401 (not 429).
	if rec := postLogin("203.0.113.11", "wrong-token"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after clear, got %d", rec.Code)
	}
}

func TestLogsStreamKeepAlive(t *testing.T) {
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	srv, err := New(Config{
		Workspace:         ws,
		Version:           "v1.0.0-test",
		Token:             "secret-test-token",
		AllowedOrigins:    []string{DefaultCORSOrigin},
		keepAliveInterval: 15 * time.Millisecond,
		followLogsFn: func(ctx context.Context, _ string, _ int, onLine func(string)) error {
			onLine("server boot line")
			select {
			case <-time.After(60 * time.Millisecond):
				onLine("after keepalive")
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
	if err != nil {
		t.Fatalf("new panelapi server: %v", err)
	}

	// Create a server instance so handleLogsStream finds it.
	createReq := httptest.NewRequest(http.MethodPost, "/api/servers", strings.NewReader(`{"name":"survival","type":"VANILLA","version":"1.21.4","memory":"4G"}`))
	createReq.Header.Set("Authorization", "Bearer secret-test-token")
	createRec := httptest.NewRecorder()
	srv.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 create, got %d: %s", createRec.Code, createRec.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/api/logs/survival/stream", nil)
	req.Header.Set("Authorization", "Bearer secret-test-token")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, ": ping\n\n") {
		t.Fatalf("expected SSE keep-alive comment in stream, got:\n%s", body)
	}
	if !strings.Contains(body, `"server boot line"`) || !strings.Contains(body, `"after keepalive"`) {
		t.Fatalf("expected streamed log lines in output, got:\n%s", body)
	}
	if !strings.Contains(body, "event: end\n") {
		t.Fatalf("expected end event in stream, got:\n%s", body)
	}
}

func TestOfficialCatalogProfiles(t *testing.T) {
	srv, ws := newTestServer(t)

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer secret-test-token")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// GET /api/servers returns official profiles with platform and title metadata.
	rec := do(http.MethodGet, "/api/servers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 /api/servers, got %d: %s", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Profiles []struct {
			Selector string  `json:"selector"`
			ID       string  `json:"id"`
			Title    string  `json:"title"`
			Source   string  `json:"source"`
			Platform string  `json:"platform"`
			ModURL   *string `json:"modUrl"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode /api/servers: %v", err)
	}
	var foundATM, foundVanilla bool
	for _, p := range listResp.Profiles {
		if p.Selector == "official:all-the-mods-10" {
			foundATM = true
			if p.Platform != "CurseForge" {
				t.Fatalf("expected CurseForge platform for all-the-mods-10, got %q", p.Platform)
			}
			if p.Title != "All The Mods 10" {
				t.Fatalf("expected prettified title for all-the-mods-10, got %q", p.Title)
			}
			if p.ModURL == nil || !strings.Contains(*p.ModURL, "curseforge.com") {
				t.Fatalf("expected CurseForge modUrl for all-the-mods-10, got %v", p.ModURL)
			}
		}
		if p.Selector == "official:vanilla" {
			foundVanilla = true
			if p.Platform != "Paper" {
				t.Fatalf("expected Paper platform for vanilla, got %q", p.Platform)
			}
		}
	}
	if !foundATM || !foundVanilla {
		t.Fatalf("expected official:all-the-mods-10 and official:vanilla in profiles (foundATM=%v, foundVanilla=%v)", foundATM, foundVanilla)
	}

	// Enable an official profile and verify its full .env is preserved verbatim.
	rec = do(http.MethodPost, "/api/servers", `{"name":"all-the-mods-10","profile":"official:all-the-mods-10"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 enabling official profile, got %d: %s", rec.Code, rec.Body.String())
	}
	cat, err := catalog.Open(ws.Dir(), "v1.0.0-test")
	if err != nil {
		t.Fatalf("open catalog: %v", err)
	}
	expectedProfile, err := cat.Resolve("official:all-the-mods-10")
	if err != nil {
		t.Fatalf("resolve official profile: %v", err)
	}
	writtenEnv, err := os.ReadFile(filepath.Join(ws.Dir(), "servers", "all-the-mods-10", "profile.env"))
	if err != nil {
		t.Fatalf("read written profile.env: %v", err)
	}
	if !bytes.Equal(writtenEnv, expectedProfile.Env) {
		t.Fatalf("expected written profile.env to match official catalog profile verbatim")
	}

	// Status exposes formatted title, platform, modUrl, and tags for the Overview page.
	rec = do(http.MethodGet, "/api/status", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 /api/status, got %d: %s", rec.Code, rec.Body.String())
	}
	var statusResp struct {
		Servers []struct {
			Name     string   `json:"name"`
			Title    string   `json:"title"`
			Platform string   `json:"platform"`
			ModURL   *string  `json:"modUrl"`
			Tags     []string `json:"tags"`
		} `json:"servers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatalf("decode /api/status: %v", err)
	}
	if len(statusResp.Servers) != 1 {
		t.Fatalf("expected 1 enabled server in status, got %d", len(statusResp.Servers))
	}
	got := statusResp.Servers[0]
	if got.Name != "all-the-mods-10" || got.Title != "All The Mods 10" || got.Platform != "CurseForge" {
		t.Fatalf("unexpected formatted status server: %+v", got)
	}
	if got.ModURL == nil || !strings.Contains(*got.ModURL, "curseforge.com") {
		t.Fatalf("expected CurseForge modUrl in status, got %v", got.ModURL)
	}

	// Error cases: duplicate enable and unknown official profile return 400.
	dupRec := do(http.MethodPost, "/api/servers", `{"name":"all-the-mods-10","profile":"official:all-the-mods-10"}`)
	if dupRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for duplicate official server, got %d: %s", dupRec.Code, dupRec.Body.String())
	}
	unknownRec := do(http.MethodPost, "/api/servers", `{"name":"ghost","profile":"official:does-not-exist"}`)
	if unknownRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown official profile, got %d: %s", unknownRec.Code, unknownRec.Body.String())
	}

	// Disable the official profile and confirm it is removed from status.
	delRec := do(http.MethodDelete, "/api/servers/all-the-mods-10", "")
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 disabling official server, got %d: %s", delRec.Code, delRec.Body.String())
	}
	rec = do(http.MethodGet, "/api/status", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatalf("decode /api/status after delete: %v", err)
	}
	if len(statusResp.Servers) != 0 {
		t.Fatalf("expected 0 servers after disable, got %d", len(statusResp.Servers))
	}
}

func TestActionErrorKeepsCause(t *testing.T) {
	srv, _ := newTestServer(t)

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer secret-test-token")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// Create a server whose profile requires a local CF_MODPACK_ZIP file that is not present.
	rec := do(http.MethodPost, "/api/servers", `{"name":"modpack-zip","type":"AUTO_CURSEFORGE","extraEnv":"CF_MODPACK_ZIP=/data/pack.zip"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 create, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = do(http.MethodPost, "/api/action/modpack-zip/start", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unmet CF_MODPACK_ZIP requirement, got %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		OK     bool   `json:"ok"`
		Error  string `json:"error"`
		Output string `json:"output"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode start error: %v", err)
	}
	if payload.OK {
		t.Fatalf("expected ok=false, got true")
	}
	if !strings.Contains(payload.Error, "unmet server requirement") || !strings.Contains(payload.Error, "CF_MODPACK_ZIP") {
		t.Fatalf("expected the requirement cause in error, got error=%q output=%q", payload.Error, payload.Output)
	}

	// Compose output must not replace the cause of the failure.
	cause := fmt.Errorf("%w: the router address 127.0.0.1:25565 is already in use", standalone.ErrConflict)
	status, body := actionFailure(cause, "Container router Starting")
	if status != http.StatusConflict || body["error"] != cause.Error() || body["output"] != "Container router Starting" {
		t.Fatalf("expected 409 with cause and output kept apart, got %d %v", status, body)
	}
	if status, _ := actionFailure(errors.New("exit status 1"), ""); status != http.StatusInternalServerError {
		t.Fatalf("expected 500 for an unknown failure, got %d", status)
	}
}

func TestCORSAllowsLoopbackOrigins(t *testing.T) {
	srv, _ := newTestServer(t)
	for origin, allowed := range map[string]bool{
		"http://localhost:4321":       true,
		"http://127.0.0.1:3777":       true,
		"http://[::1]:8080":           true,
		DefaultCORSOrigin:             true,
		"https://evil.example":        false,
		"http://localhost.evil.com":   false,
		"file://localhost/panel.html": false,
	} {
		req := httptest.NewRequest(http.MethodOptions, "/api/status", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		got := rec.Header().Get("Access-Control-Allow-Origin")
		if allowed && got != origin {
			t.Fatalf("expected CORS for %q, got %q", origin, got)
		}
		if !allowed && got != "" {
			t.Fatalf("expected no CORS for %q, got %q", origin, got)
		}
	}
}
