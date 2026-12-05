package standalone

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

// Fake Cloudflare Named Tunnel tokens in the format of ParseCloudflareTunnelToken.
const (
	tunnelTokToken = "eyJhIjoiYWNjdC10dW5uZWwtdG9rIiwidCI6InR1bm5lbC10dW5uZWwtdG9rIiwicyI6InNlY3JldC10dW5uZWwtdG9rIn0" // base64 of {"a":"acct-tunnel-tok","t":"tunnel-tunnel-tok","s":"secret-tunnel-tok"}
)

func TestUpdateNetworkAndNipIO(t *testing.T) {
	ws := testWorkspace(t)

	domain, err := NipIODomain("192.168.1.42")
	if err != nil {
		t.Fatal(err)
	}
	if domain != "192.168.1.42.nip.io" {
		t.Fatalf("got %q, want 192.168.1.42.nip.io", domain)
	}
	if _, err := NipIODomain("not-an-ip"); err == nil {
		t.Fatal("expected error for invalid IPv4")
	}

	if err := ws.UpdateNetwork(NetworkConfig{
		BindAddress: "0.0.0.0",
		Port:        25566,
		RouteDomain: domain,
	}); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(ws.Dir())
	if err != nil {
		t.Fatal(err)
	}
	netCfg := reopened.Network()
	if netCfg.BindAddress != "0.0.0.0" || netCfg.Port != 25566 || netCfg.RouteDomain != "192.168.1.42.nip.io" {
		t.Fatalf("unexpected persisted network config: %+v", netCfg)
	}

	if err := ws.UpdateNetwork(NetworkConfig{BindAddress: "bad", Port: 25565, RouteDomain: "localhost"}); err == nil {
		t.Fatal("expected validation error for bad bindAddress")
	}
}

func TestUpdateServerConfigPreservesModpackVars(t *testing.T) {
	ws := testWorkspace(t)
	profile := catalog.Profile{
		ID:     "atm10",
		Source: "official",
		Env: []byte(
			"TYPE=AUTO_CURSEFORGE\nVERSION=1.21.1\nMEMORY=8G\nCF_SLUG=all-the-mods-10\nDIFFICULTY=normal\n",
		),
	}
	if err := ws.Create("atm10", profile); err != nil {
		t.Fatal(err)
	}

	if err := ws.UpdateServerConfig("atm10", ServerConfigEdit{
		Memory:     "12G",
		MaxPlayers: "30",
		Difficulty: "hard",
		MOTD:       "Friends ATM10 Server",
		OnlineMode: "false",
		ExtraEnv:   "VIEW_DISTANCE=12\n",
	}); err != nil {
		t.Fatal(err)
	}

	inst, err := ws.Instance("atm10")
	if err != nil {
		t.Fatal(err)
	}
	if inst.Memory != "12G" || inst.MaxPlayers != 30 || inst.Difficulty != "hard" {
		t.Fatalf("unexpected updated instance: %+v", inst)
	}
	if inst.MOTD != "Friends ATM10 Server" {
		t.Fatalf("unexpected MOTD: %q", inst.MOTD)
	}
	if inst.Env["CF_SLUG"] != "all-the-mods-10" {
		t.Fatalf("expected CF_SLUG to be preserved, got %q", inst.Env["CF_SLUG"])
	}
	if inst.Env["VIEW_DISTANCE"] != "12" || inst.Env["ONLINE_MODE"] != "false" {
		t.Fatalf("expected extra and online_mode vars to be persisted, got %+v", inst.Env)
	}
}

func TestSyncCloudflareDNS(t *testing.T) {
	var created []cfDNSRecord
	var updated []cfDNSRecord

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer cf-test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/zones":
			name := r.URL.Query().Get("name")
			if name == "example.com" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"success": true,
					"result":  []cfZone{{ID: "zone-123", Name: "example.com"}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []cfZone{}})
		case r.Method == http.MethodGet && r.URL.Path == "/zones/zone-123/dns_records":
			if r.URL.Query().Get("name") == "mc.example.com" && r.URL.Query().Get("type") == "A" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"success": true,
					"result":  []cfDNSRecord{{ID: "rec-existing", Type: "A", Name: "mc.example.com"}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []cfDNSRecord{}})
		case r.Method == http.MethodPost && r.URL.Path == "/zones/zone-123/dns_records":
			var rec cfDNSRecord
			_ = json.NewDecoder(r.Body).Decode(&rec)
			created = append(created, rec)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		case r.Method == http.MethodPut && r.URL.Path == "/zones/zone-123/dns_records/rec-existing":
			var rec cfDNSRecord
			_ = json.NewDecoder(r.Body).Decode(&rec)
			updated = append(updated, rec)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	res, err := SyncCloudflareDNS(t.Context(), CloudflareDNSRequest{
		APIToken:    "cf-test-token",
		RouteDomain: "mc.example.com",
		IP:          "203.0.113.10",
		Port:        25570,
		BaseURL:     srv.URL,
		HTTPClient:  srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ZoneName != "example.com" || res.IP != "203.0.113.10" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if len(updated) != 1 || updated[0].Name != "mc.example.com" || updated[0].Proxied {
		t.Fatalf("expected updated DNS-only A record, got %+v", updated)
	}
	if len(created) != 2 {
		t.Fatalf("expected wildcard A + SRV created, got %+v", created)
	}
	if created[0].Name != "*.mc.example.com" || created[0].Proxied {
		t.Fatalf("expected DNS-only wildcard A record, got %+v", created[0])
	}
	if created[1].Type != "SRV" || !strings.HasPrefix(created[1].Name, "_minecraft._tcp.") {
		t.Fatalf("expected SRV record, got %+v", created[1])
	}
}

func TestSaveTunnelAndDNSSurviveOpenAndNetworkChange(t *testing.T) {
	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", "")
	t.Setenv("CLOUDFLARE_DNS_API_TOKEN", "")
	ws := testWorkspace(t)
	wantTunnel := TunnelConfig{Enabled: true, Provider: TunnelCloudflareNamed, Listen: "0.0.0.0:9090", CloudflareTunnelToken: tunnelTokToken}
	wantDNS := CloudflareDNSConfig{Enabled: true, APIToken: "dns-tok", TargetIP: "203.0.113.10"}
	if err := ws.SaveTunnel(TunnelConfig{Enabled: true, Provider: " Cloudflare-Named ", Listen: "0.0.0.0:9090", CloudflareTunnelToken: " " + tunnelTokToken + " "}); err != nil {
		t.Fatal(err)
	}
	if err := ws.SaveCloudflareDNS(CloudflareDNSConfig{Enabled: true, APIToken: "dns-tok", TargetIP: " 203.0.113.10 "}); err != nil {
		t.Fatal(err)
	}
	if err := ws.UpdateNetwork(NetworkConfig{BindAddress: "0.0.0.0", Port: 25565, RouteDomain: "localhost"}); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(ws.Dir(), workspaceDir, workspaceConfig)
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("workspace.json mode = %v, want 0600", info.Mode().Perm())
	}
	reopened, err := Open(ws.Dir())
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Tunnel(); got != wantTunnel {
		t.Fatalf("Tunnel() = %+v, want %+v", got, wantTunnel)
	}
	if got := reopened.CloudflareDNS(); got != wantDNS {
		t.Fatalf("CloudflareDNS() = %+v, want %+v", got, wantDNS)
	}
	if reopened.CloudflareTunnelToken() != tunnelTokToken || reopened.CloudflareDNSAPIToken() != "dns-tok" {
		t.Fatal("expected tokens from workspace.json")
	}

	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", "env-tunnel")
	t.Setenv("CLOUDFLARE_DNS_API_TOKEN", "env-dns")
	if reopened.CloudflareTunnelToken() != "env-tunnel" || reopened.CloudflareDNSAPIToken() != "env-dns" {
		t.Fatal("expected environment tokens to win over workspace.json")
	}
}

func TestTunnelAndDNSSettingsAreValidated(t *testing.T) {
	ws := testWorkspace(t)
	for _, cfg := range []TunnelConfig{
		{Provider: "ngrok"},
		{Provider: TunnelNone},
		{Enabled: true},
		{Enabled: true, Provider: TunnelCloudflareNamed},
		{Provider: TunnelTailscale, Listen: "no-port"},
	} {
		if err := ws.SaveTunnel(cfg); err == nil {
			t.Fatalf("expected SaveTunnel(%+v) to fail", cfg)
		}
	}
	if err := ws.SaveCloudflareDNS(CloudflareDNSConfig{TargetIP: "2001:db8::1"}); err == nil {
		t.Fatal("expected SaveCloudflareDNS to reject an IPv6 target")
	}
	if err := ws.SaveCloudflareDNS(CloudflareDNSConfig{Enabled: true}); err == nil {
		t.Fatal("expected SaveCloudflareDNS to reject an enabled sync without a token")
	}
	// A disabled block keeps an incomplete Named Tunnel: the token can come later.
	if err := ws.SaveTunnel(TunnelConfig{Provider: TunnelCloudflareNamed}); err != nil {
		t.Fatalf("disabled tunnel block: %v", err)
	}

	ws = testWorkspace(t) // a fresh workspace.json with no tunnel block
	file := filepath.Join(ws.Dir(), workspaceDir, workspaceConfig)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.Replace(raw, []byte(`"port": 25565`), []byte(`"port": 25565, "tunnel": {"provider": "ngrok"}`), 1)
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ws.Dir()); err == nil || !strings.Contains(err.Error(), "tunnel.provider") {
		t.Fatalf("Open error = %v, want tunnel.provider error", err)
	}
}

func TestStartServeDaemonRefusesPortInUse(t *testing.T) {
	ws := testWorkspace(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	_, err = ws.StartServeDaemonWithTunnel("/nonexistent/mcservers", nil, ln.Addr().String(), "tok", "")
	if err == nil || !strings.Contains(err.Error(), "already in use") {
		t.Fatalf("StartServeDaemonWithTunnel error = %v, want already in use", err)
	}
}

func TestParseCloudflareTunnelToken(t *testing.T) {
	for _, raw := range []string{
		tunnelTokToken,
		"  " + tunnelTokToken + "\n",
		"cloudflared tunnel run --token " + tunnelTokToken,
		"sudo cloudflared service install '" + tunnelTokToken + "'",
	} {
		got, err := ParseCloudflareTunnelToken(raw)
		if err != nil || got != tunnelTokToken {
			t.Fatalf("ParseCloudflareTunnelToken(%q) = %q, %v; want the token", raw, got, err)
		}
	}
	for _, raw := range []string{
		"",
		"not-a-token",
		tunnelTokToken + "C", // a stray character after a pasted token
		tunnelTokToken[:len(tunnelTokToken)-4],
		"eyJhIjoiYWNjdCJ9", // {"a":"acct"} without t and s
	} {
		if _, err := ParseCloudflareTunnelToken(raw); err == nil {
			t.Fatalf("ParseCloudflareTunnelToken(%q) must fail", raw)
		}
	}
	ws := testWorkspace(t)
	if err := ws.SaveTunnel(TunnelConfig{Enabled: true, Provider: TunnelCloudflareNamed, CloudflareTunnelToken: tunnelTokToken + "C"}); err == nil {
		t.Fatal("SaveTunnel must reject a token with a stray character")
	}
}
