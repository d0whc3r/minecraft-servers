package standalone

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestServeAutostartSplitSecretsAndManifests(t *testing.T) {
	ws := testWorkspace(t)
	spec := ws.buildServeAutostartSpec("/usr/local/bin/mcservers", []string{
		"--listen", "127.0.0.1:8080",
		"--token", "api-secret-123",
		"--cors-origin", "https://example.com",
		"--tunnel", "cloudflare",
		"--tunnel-token=cf-secret-456",
	})

	if spec.Env["MCSERVERS_API_TOKEN"] != "api-secret-123" {
		t.Fatalf("expected api token in env, got %+v", spec.Env)
	}
	if spec.Env["CLOUDFLARE_TUNNEL_TOKEN"] != "cf-secret-456" {
		t.Fatalf("expected tunnel token in env, got %+v", spec.Env)
	}
	joinedArgs := strings.Join(spec.Args, " ")
	if strings.Contains(joinedArgs, "api-secret-123") || strings.Contains(joinedArgs, "cf-secret-456") {
		t.Fatalf("secrets must not remain in CLI args: %q", joinedArgs)
	}

	plist := launchdPlistContent(spec, ensureDarwinPATH("/usr/bin:/bin"))
	for _, want := range []string{
		"<key>RunAtLoad</key>\n\t<true/>",
		"<key>KeepAlive</key>\n\t<true/>",
		"<key>MCSERVERS_API_TOKEN</key>\n\t\t<string>api-secret-123</string>",
		"<key>CLOUDFLARE_TUNNEL_TOKEN</key>\n\t\t<string>cf-secret-456</string>",
		"/opt/homebrew/bin",
		launchdLabel(spec.ServiceID),
	} {
		if !strings.Contains(plist, want) {
			t.Fatalf("launchd plist missing %q:\n%s", want, plist)
		}
	}

	unit := systemdUnitContent(spec)
	for _, want := range []string{
		"Restart=on-failure",
		"WantedBy=default.target",
		`Environment="MCSERVERS_API_TOKEN=api-secret-123"`,
		`Environment="CLOUDFLARE_TUNNEL_TOKEN=cf-secret-456"`,
		`ExecStart="/usr/local/bin/mcservers"`,
	} {
		if !strings.Contains(unit, want) {
			t.Fatalf("systemd unit missing %q:\n%s", want, unit)
		}
	}
}

func TestServeAutostartInstallAndRemove(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("LaunchAgent filesystem check runs on darwin")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)

	ws := testWorkspace(t)
	spec := ws.buildServeAutostartSpec("/usr/local/bin/mcservers", []string{
		"--listen", "127.0.0.1:8080",
		"--token", "tok-abc",
	})
	if err := installServeAutostart(spec); err != nil {
		t.Fatalf("installServeAutostart: %v", err)
	}

	plistPath := filepath.Join(home, "Library", "LaunchAgents", launchdLabel(spec.ServiceID)+".plist")
	info, err := os.Stat(plistPath)
	if err != nil {
		t.Fatalf("expected plist at %s: %v", plistPath, err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("plist mode = %o, want 0600", perm)
	}

	if err := removeServeAutostart(ws.dir); err != nil {
		t.Fatalf("removeServeAutostart: %v", err)
	}
	if _, err := os.Stat(plistPath); !os.IsNotExist(err) {
		t.Fatalf("expected plist removed, stat err = %v", err)
	}
	// Removing again when absent must be a clean no-op.
	if err := removeServeAutostart(ws.dir); err != nil {
		t.Fatalf("second removeServeAutostart: %v", err)
	}
}
