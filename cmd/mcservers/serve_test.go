package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

// Fake Cloudflare Named Tunnel tokens in the format of ParseCloudflareTunnelToken.
const (
	fromWorkspaceToken = "eyJhIjoiYWNjdC1mcm9tLXdvcmtzcGFjZSIsInQiOiJ0dW5uZWwtZnJvbS13b3Jrc3BhY2UiLCJzIjoic2VjcmV0LWZyb20td29ya3NwYWNlIn0" // base64 of {"a":"acct-from-workspace","t":"tunnel-from-workspace","s":"secret-from-workspace"}
	fromEnvToken       = "eyJhIjoiYWNjdC1mcm9tLWVudiIsInQiOiJ0dW5uZWwtZnJvbS1lbnYiLCJzIjoic2VjcmV0LWZyb20tZW52In0"                         // base64 of {"a":"acct-from-env","t":"tunnel-from-env","s":"secret-from-env"}
	fromFlagToken      = "eyJhIjoiYWNjdC1mcm9tLWZsYWciLCJ0IjoidHVubmVsLWZyb20tZmxhZyIsInMiOiJzZWNyZXQtZnJvbS1mbGFnIn0"                     // base64 of {"a":"acct-from-flag","t":"tunnel-from-flag","s":"secret-from-flag"}
)

func TestResolveServeAddr(t *testing.T) {
	fakeIfaces := map[string][]net.Addr{
		"eth0": {
			&net.IPNet{IP: net.ParseIP("fe80::1"), Mask: net.CIDRMask(64, 128)},
			&net.IPNet{IP: net.ParseIP("192.168.1.50"), Mask: net.CIDRMask(24, 32)},
		},
		"v6only": {
			&net.IPNet{IP: net.ParseIP("2001:db8::42"), Mask: net.CIDRMask(64, 128)},
		},
		"empty0": {},
	}
	lookup := func(name string) ([]net.Addr, error) {
		addrs, ok := fakeIfaces[name]
		if !ok {
			return nil, errors.New("no such network interface")
		}
		return addrs, nil
	}

	tests := []struct {
		name    string
		opts    serveAddrOptions
		want    string
		wantErr string
	}{
		{
			name: "defaults to loopback on 8080",
			opts: serveAddrOptions{Port: defaultServePort},
			want: "127.0.0.1:8080",
		},
		{
			name: "global flag listens on 0.0.0.0",
			opts: serveAddrOptions{Global: true, Port: defaultServePort},
			want: "0.0.0.0:8080",
		},
		{
			name: "global flag with custom port",
			opts: serveAddrOptions{Global: true, Port: 9090, PortSet: true},
			want: "0.0.0.0:9090",
		},
		{
			name: "bind global keyword maps to 0.0.0.0",
			opts: serveAddrOptions{Bind: "global", BindSet: true, Port: defaultServePort},
			want: "0.0.0.0:8080",
		},
		{
			name: "bind IPv4 address with custom port",
			opts: serveAddrOptions{Bind: "10.0.0.5", BindSet: true, Port: 9100, PortSet: true},
			want: "10.0.0.5:9100",
		},
		{
			name: "bind IPv6 address joins host and port properly",
			opts: serveAddrOptions{Bind: "::1", BindSet: true, Port: 8080},
			want: "[::1]:8080",
		},
		{
			name: "bind interface name resolves IPv4",
			opts: serveAddrOptions{Bind: "eth0", BindSet: true, Port: 8080},
			want: "192.168.1.50:8080",
		},
		{
			name: "bind IPv6-only interface resolves IPv6",
			opts: serveAddrOptions{Bind: "v6only", BindSet: true, Port: 8080},
			want: "[2001:db8::42]:8080",
		},
		{
			name: "listen accepts explicit 0.0.0.0:port",
			opts: serveAddrOptions{Listen: "0.0.0.0:9090", ListenSet: true, Port: defaultServePort},
			want: "0.0.0.0:9090",
		},
		{
			name: "listen accepts global:port",
			opts: serveAddrOptions{Listen: "global:9090", ListenSet: true, Port: defaultServePort},
			want: "0.0.0.0:9090",
		},
		{
			name: "listen accepts interface:port",
			opts: serveAddrOptions{Listen: "eth0:8081", ListenSet: true, Port: defaultServePort},
			want: "192.168.1.50:8081",
		},
		{
			name: "listen accepts wildcard port only",
			opts: serveAddrOptions{Listen: ":8080", ListenSet: true, Port: defaultServePort},
			want: ":8080",
		},
		{
			name:    "rejects listen combined with global",
			opts:    serveAddrOptions{Listen: "127.0.0.1:8080", ListenSet: true, Global: true, Port: defaultServePort},
			wantErr: "cannot be combined",
		},
		{
			name:    "rejects listen combined with bind",
			opts:    serveAddrOptions{Listen: "127.0.0.1:8080", ListenSet: true, Bind: "eth0", BindSet: true, Port: defaultServePort},
			wantErr: "cannot be combined",
		},
		{
			name:    "rejects global combined with bind",
			opts:    serveAddrOptions{Global: true, Bind: "eth0", BindSet: true, Port: defaultServePort},
			wantErr: "cannot be combined",
		},
		{
			name:    "rejects out-of-range port",
			opts:    serveAddrOptions{Port: 70000, PortSet: true},
			wantErr: "invalid --port",
		},
		{
			name:    "rejects unknown network interface",
			opts:    serveAddrOptions{Bind: "doesnotexist0", BindSet: true, Port: defaultServePort},
			wantErr: "neither a valid IP address nor a network interface",
		},
		{
			name:    "rejects interface with no IP addresses",
			opts:    serveAddrOptions{Bind: "empty0", BindSet: true, Port: defaultServePort},
			wantErr: "has no IP addresses",
		},
		{
			name:    "rejects malformed listen address",
			opts:    serveAddrOptions{Listen: "not-a-host-port", ListenSet: true, Port: defaultServePort},
			wantErr: "invalid --listen",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveServeAddr(tc.opts, lookup)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil (addr=%q)", tc.wantErr, got)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServeTokenSources(t *testing.T) {
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defaults, err := os.OpenFile(ws.DefaultsEnvPath(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := defaults.WriteString("MCSERVERS_API_TOKEN=from-defaults\n"); err != nil {
		t.Fatal(err)
	}
	if err := defaults.Close(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MCSERVERS_API_TOKEN", "")
	if got, err := serveToken("", ws); err != nil || got != "from-defaults" {
		t.Fatalf("defaults.env token: got %q, %v", got, err)
	}
	t.Setenv("MCSERVERS_API_TOKEN", fromEnvToken)
	if got, err := serveToken("", ws); err != nil || got != fromEnvToken {
		t.Fatalf("environment must win over defaults.env: got %q, %v", got, err)
	}
	if got, err := serveToken(fromFlagToken, ws); err != nil || got != fromFlagToken {
		t.Fatalf("--token must win: got %q, %v", got, err)
	}
}

func TestServeTunnelSources(t *testing.T) {
	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", "")
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	save := func(cfg standalone.TunnelConfig) {
		t.Helper()
		if err := ws.SaveTunnel(cfg); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name, flagProvider string, providerSet bool, flagToken, wantProvider, wantToken string) {
		t.Helper()
		provider, token, err := serveTunnel(flagProvider, providerSet, flagToken, ws)
		if err != nil || provider != wantProvider || token != wantToken {
			t.Fatalf("%s: got (%q, %q, %v), want (%q, %q)", name, provider, token, err, wantProvider, wantToken)
		}
	}

	check("nothing set", "none", false, "", "", "")
	if _, _, err := serveTunnel("cloudflare-named", true, "", ws); err == nil {
		t.Fatal("--tunnel cloudflare-named without a token must fail")
	}

	save(standalone.TunnelConfig{CloudflareTunnelToken: fromWorkspaceToken})
	check("disabled block does not start a tunnel from its token", "none", false, "", "", "")
	check("explicit --tunnel cloudflare-named uses workspace token", "cloudflare-named", true, "", "cloudflare", fromWorkspaceToken)

	save(standalone.TunnelConfig{Enabled: true, CloudflareTunnelToken: fromWorkspaceToken})
	check("enabled token implies named tunnel", "none", false, "", "cloudflare", fromWorkspaceToken)
	check("explicit --tunnel none wins over enabled block", "none", true, "", "none", "")
	check("explicit --tunnel tailscale ignores workspace token", "tailscale", true, "", "tailscale", "")

	save(standalone.TunnelConfig{Enabled: true, Provider: "cloudflare-named", CloudflareTunnelToken: fromWorkspaceToken})
	check("enabled named tunnel", "none", false, "", "cloudflare", fromWorkspaceToken)
	save(standalone.TunnelConfig{Enabled: false, Provider: "cloudflare-named", CloudflareTunnelToken: fromWorkspaceToken})
	check("disabled named tunnel", "none", false, "", "", "")

	save(standalone.TunnelConfig{Enabled: true, Provider: "cloudflare", CloudflareTunnelToken: fromWorkspaceToken})
	check("enabled quick tunnel keeps no token", "none", false, "", "cloudflare", "")

	save(standalone.TunnelConfig{Enabled: true, Provider: "tailscale", CloudflareTunnelToken: fromWorkspaceToken})
	check("enabled tailscale", "none", false, "", "tailscale", "")
	check("--tunnel-token wins over workspace provider", "none", false, fromFlagToken, "cloudflare", fromFlagToken)

	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", fromEnvToken)
	save(standalone.TunnelConfig{Enabled: false, Provider: "tailscale"})
	check("disabled block wins over environment token", "none", false, "", "", "")
	save(standalone.TunnelConfig{})
	check("environment token alone starts a named tunnel", "none", false, "", "cloudflare", fromEnvToken)
	save(standalone.TunnelConfig{Enabled: true, Provider: "cloudflare-named", CloudflareTunnelToken: fromWorkspaceToken})
	check("environment wins over workspace token", "none", false, "", "cloudflare", fromEnvToken)
	check("--tunnel-token wins over environment", "cloudflare", true, fromFlagToken, "cloudflare", fromFlagToken)
}

func TestRunServeWritesStateAndCleansUp(t *testing.T) {
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve free port: %v", err)
	}
	addr := probe.Addr().String()
	_ = probe.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var out, stderr bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- runServe(ctx, dir, []string{"--listen", addr, "--token", "fg-token-99"}, &out, &stderr)
	}()

	var state standalone.ServeState
	var running bool
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		state, running, err = ws.ServeStatus()
		if err == nil && running {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !running {
		t.Fatalf("expected foreground runServe to write serve.json; err=%v stderr=%q", err, stderr.String())
	}
	if state.PID != os.Getpid() || state.Token != "fg-token-99" || state.Listen != addr {
		t.Fatalf("unexpected serve state: %+v", state)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("runServe returned error on shutdown: %v", err)
	}
	if _, running, err := ws.ServeStatus(); err != nil || running {
		t.Fatalf("expected serve.json removed on shutdown: running=%v err=%v", running, err)
	}
}

func TestRunServeStartLoadsSavedSettings(t *testing.T) {
	t.Setenv("MCSERVERS_API_TOKEN", "")
	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", "")
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "defaults.env"), []byte("MCSERVERS_API_TOKEN=saved-api-token\n"), 0o600); err != nil {
		t.Fatalf("write defaults.env: %v", err)
	}
	if err := ws.SaveTunnel(standalone.TunnelConfig{
		Enabled: false,
		Listen:  "127.0.0.1:9191",
	}); err != nil {
		t.Fatalf("save tunnel config: %v", err)
	}

	origStart := startServeDaemon
	t.Cleanup(func() { startServeDaemon = origStart })

	var gotExe, gotListen, gotToken, gotProvider string
	var gotArgs []string
	startServeDaemon = func(ws standalone.Workspace, exePath string, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
		gotExe = exePath
		gotArgs = append([]string(nil), serveArgs...)
		gotListen = listenAddr
		gotToken = token
		gotProvider = providerLabel
		return ws.NewServeState(4242, listenAddr, token, providerLabel, ""), nil
	}

	var out, stderr bytes.Buffer
	if err := runServe(context.Background(), dir, []string{"start"}, &out, &stderr); err != nil {
		t.Fatalf("runServe start error: %v", err)
	}
	if gotExe != "" {
		t.Errorf("exePath = %q, want empty (default current executable)", gotExe)
	}
	if gotListen != "127.0.0.1:9191" {
		t.Errorf("listen = %q, want 127.0.0.1:9191", gotListen)
	}
	if gotToken != "saved-api-token" {
		t.Errorf("token = %q, want saved-api-token", gotToken)
	}
	if gotProvider != "" {
		t.Errorf("provider = %q, want empty", gotProvider)
	}
	if !strings.Contains(strings.Join(gotArgs, " "), "--listen 127.0.0.1:9191") {
		t.Errorf("serveArgs = %v, want saved --listen", gotArgs)
	}
	if !strings.Contains(out.String(), "Management API started in background (PID 4242)") {
		t.Errorf("unexpected output: %q", out.String())
	}
}

func TestRunServeRestartStartsFreshDaemon(t *testing.T) {
	t.Setenv("MCSERVERS_API_TOKEN", "")
	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", "")
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}

	origStart := startServeDaemon
	t.Cleanup(func() { startServeDaemon = origStart })

	called := 0
	startServeDaemon = func(ws standalone.Workspace, exePath string, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
		called++
		return ws.NewServeState(5151, listenAddr, token, providerLabel, ""), nil
	}

	var out, stderr bytes.Buffer
	if err := runServe(context.Background(), dir, []string{"restart", "--listen", "127.0.0.1:8181", "--token", "tok-r"}, &out, &stderr); err != nil {
		t.Fatalf("runServe restart error: %v", err)
	}
	if called != 1 {
		t.Fatalf("startServeDaemon called %d times, want 1", called)
	}
	if !strings.Contains(out.String(), "PID 5151") {
		t.Errorf("unexpected output: %q", out.String())
	}
}

func TestRestartServeAfterUpgrade(t *testing.T) {
	t.Setenv("MCSERVERS_API_TOKEN", "")
	t.Setenv("CLOUDFLARE_TUNNEL_TOKEN", "")

	t.Run("skips when serve is not running", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init workspace: %v", err)
		}
		origStart := startServeDaemon
		t.Cleanup(func() { startServeDaemon = origStart })
		called := false
		startServeDaemon = func(ws standalone.Workspace, exePath string, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
			called = true
			return standalone.ServeState{}, nil
		}
		var out, stderr bytes.Buffer
		restartServeAfterUpgrade(dir, "/usr/local/bin/mcservers", &out, &stderr)
		if called {
			t.Fatal("expected startServeDaemon not to be called when serve is not running")
		}
		if out.Len() != 0 || stderr.Len() != 0 {
			t.Fatalf("expected silent skip, got out=%q stderr=%q", out.String(), stderr.String())
		}
	})

	t.Run("restarts running serve with upgraded binary and reports error on failure", func(t *testing.T) {
		dir := t.TempDir()
		if err := standalone.Init(dir); err != nil {
			t.Fatalf("init workspace: %v", err)
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			t.Fatalf("open workspace: %v", err)
		}

		// Spawn a lightweight foreground serve so StopServe has a real live process to stop.
		probe, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("reserve port: %v", err)
		}
		addr := probe.Addr().String()
		_ = probe.Close()

		cmd := exec.Command("sleep", "30")
		if err := cmd.Start(); err != nil {
			t.Skipf("cannot start helper process: %v", err)
		}
		t.Cleanup(func() {
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
				_, _ = cmd.Process.Wait()
			}
		})

		if err := ws.SaveServeState(ws.NewServeState(cmd.Process.Pid, addr, "prev-token", "", "")); err != nil {
			t.Fatalf("save serve state: %v", err)
		}

		origStart := startServeDaemon
		t.Cleanup(func() { startServeDaemon = origStart })

		var gotExe, gotListen, gotToken string
		startServeDaemon = func(ws standalone.Workspace, exePath string, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
			gotExe = exePath
			gotListen = listenAddr
			gotToken = token
			return ws.NewServeState(7777, listenAddr, token, providerLabel, ""), nil
		}

		var out, stderr bytes.Buffer
		restartServeAfterUpgrade(dir, "/opt/bin/mcservers-new", &out, &stderr)
		_, _ = cmd.Process.Wait()

		if gotExe != "/opt/bin/mcservers-new" {
			t.Errorf("exePath = %q, want /opt/bin/mcservers-new", gotExe)
		}
		if gotListen != addr {
			t.Errorf("listen = %q, want %q", gotListen, addr)
		}
		if gotToken != "prev-token" {
			t.Errorf("token = %q, want prev-token", gotToken)
		}
		if !strings.Contains(out.String(), "Restarted management API (PID 7777)") {
			t.Errorf("unexpected stdout: %q (stderr=%q)", out.String(), stderr.String())
		}

		// Error path: startServeDaemon fails -> warning printed to stderr.
		cmd2 := exec.Command("sleep", "30")
		if err := cmd2.Start(); err != nil {
			t.Skipf("cannot start helper process: %v", err)
		}
		t.Cleanup(func() {
			if cmd2.Process != nil {
				_ = cmd2.Process.Kill()
				_, _ = cmd2.Process.Wait()
			}
		})
		if err := ws.SaveServeState(ws.NewServeState(cmd2.Process.Pid, addr, "prev-token", "", "")); err != nil {
			t.Fatalf("save serve state: %v", err)
		}
		startServeDaemon = func(ws standalone.Workspace, exePath string, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
			return standalone.ServeState{}, errors.New("port already in use")
		}
		out.Reset()
		stderr.Reset()
		restartServeAfterUpgrade(dir, "/opt/bin/mcservers-new", &out, &stderr)
		_, _ = cmd2.Process.Wait()
		if !strings.Contains(stderr.String(), "restarting management API failed: port already in use") {
			t.Errorf("expected restart failure warning on stderr, got %q", stderr.String())
		}
	})
}
