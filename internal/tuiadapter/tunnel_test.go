package tuiadapter

import (
	"slices"
	"testing"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/ui"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

// Fake Cloudflare Named Tunnel tokens in the format of ParseCloudflareTunnelToken.
const (
	typedTokenToken = "eyJhIjoiYWNjdC10eXBlZC10b2tlbiIsInQiOiJ0dW5uZWwtdHlwZWQtdG9rZW4iLCJzIjoic2VjcmV0LXR5cGVkLXRva2VuIn0" // base64 of {"a":"acct-typed-token","t":"tunnel-typed-token","s":"secret-typed-token"}
)

func tunnelTestService(t *testing.T) *Service {
	t.Helper()
	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", "")
	t.Setenv("CLOUDFLARE_DNS_API_TOKEN", "")
	t.Setenv("MCSERVERS_API_TOKEN", "")
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	return New(ws)
}

func TestStartServeSavesAndReusesTunnelToken(t *testing.T) {
	svc := tunnelTestService(t)
	var gotArgs []string
	svc.startServeFn = func(_ standalone.Workspace, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
		gotArgs = serveArgs
		return standalone.ServeState{PID: 1, URL: "http://" + listenAddr, Token: token, TunnelProvider: providerLabel}, nil
	}

	if _, err := svc.StartServe(ui.ServeOptions{Listen: "0.0.0.0:9090", Tunnel: "cloudflare-named", TunnelToken: typedTokenToken}); err != nil {
		t.Fatalf("StartServe: %v", err)
	}
	reopened, err := standalone.Open(svc.WorkspaceDir())
	if err != nil {
		t.Fatal(err)
	}
	want := standalone.TunnelConfig{Enabled: true, Provider: "cloudflare-named", Listen: "0.0.0.0:9090", CloudflareTunnelToken: typedTokenToken}
	if got := reopened.Tunnel(); got != want {
		t.Fatalf("saved tunnel = %+v, want %+v", got, want)
	}

	info, err := svc.NetworkInfo()
	if err != nil {
		t.Fatal(err)
	}
	if !info.TunnelEnabled || info.TunnelProvider != "cloudflare-named" || info.ServeListen != "0.0.0.0:9090" || info.CloudflareTunnelToken != typedTokenToken {
		t.Fatalf("NetworkInfo = %+v, want the saved tunnel settings", info)
	}

	if _, err := svc.StartServe(ui.ServeOptions{Tunnel: "cloudflare-named"}); err != nil {
		t.Fatalf("StartServe without a typed token: %v", err)
	}
	if !slices.Contains(gotArgs, typedTokenToken) {
		t.Fatalf("serve args %v must reuse the saved token", gotArgs)
	}

	if _, err := svc.StartServe(ui.ServeOptions{Listen: "0.0.0.0:9090", Tunnel: "none"}); err != nil {
		t.Fatalf("StartServe without a tunnel: %v", err)
	}
	if slices.Contains(gotArgs, "--tunnel") {
		t.Fatalf("serve args %v must start no tunnel", gotArgs)
	}
	reopened, err = standalone.Open(svc.WorkspaceDir())
	if err != nil {
		t.Fatal(err)
	}
	want.Enabled = false
	if got := reopened.Tunnel(); got != want {
		t.Fatalf("tunnel after Local / LAN only = %+v, want %+v", got, want)
	}
}

func TestSaveCloudflareDNSKeepsSettingsWhenOff(t *testing.T) {
	svc := tunnelTestService(t)
	if err := svc.SaveCloudflareDNS(true, "", ""); err == nil {
		t.Fatal("expected an error for an enabled sync without a token")
	}
	if err := svc.SaveCloudflareDNS(false, "dns-token", "203.0.113.10"); err != nil {
		t.Fatalf("SaveCloudflareDNS: %v", err)
	}
	reopened, err := standalone.Open(svc.WorkspaceDir())
	if err != nil {
		t.Fatal(err)
	}
	want := standalone.CloudflareDNSConfig{APIToken: "dns-token", TargetIP: "203.0.113.10"}
	if got := reopened.CloudflareDNS(); got != want {
		t.Fatalf("saved DNS settings = %+v, want %+v", got, want)
	}
	info, err := svc.NetworkInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.CloudflareDNSEnabled || info.CloudflareDNSAPIToken != "dns-token" {
		t.Fatalf("NetworkInfo = %+v, want the switch off and the token kept", info)
	}
}
