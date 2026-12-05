package main

import (
	"context"
	"errors"
	"io"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestResolveTunnelConfig(t *testing.T) {
	foundBin := func(name string) (string, error) {
		switch name {
		case "cloudflared":
			return "/usr/local/bin/cloudflared", nil
		case "tailscale":
			return "/usr/local/bin/tailscale", nil
		default:
			return "", errors.New("not found")
		}
	}
	missingBin := func(string) (string, error) {
		return "", errors.New("executable file not found in $PATH")
	}

	tests := []struct {
		name       string
		provider   string
		token      string
		listenAddr string
		lookPath   func(string) (string, error)
		want       tunnelConfig
		wantErr    string
	}{
		{
			name:       "disabled by default",
			provider:   "none",
			listenAddr: "127.0.0.1:8080",
			lookPath:   missingBin,
			want:       tunnelConfig{},
		},
		{
			name:       "quick tunnel targets loopback when serve is global",
			provider:   "cloudflare",
			listenAddr: "0.0.0.0:8080",
			lookPath:   foundBin,
			want: tunnelConfig{
				Enabled:  true,
				Provider: "cloudflare",
				Binary:   "/usr/local/bin/cloudflared",
				Args:     []string{"tunnel", "--no-autoupdate", "--url", "http://127.0.0.1:8080"},
				IsNamed:  false,
			},
		},
		{
			name:       "quick tunnel preserves explicit bind IP",
			provider:   "cloudflare",
			listenAddr: "192.168.1.50:9090",
			lookPath:   foundBin,
			want: tunnelConfig{
				Enabled:  true,
				Provider: "cloudflare",
				Binary:   "/usr/local/bin/cloudflared",
				Args:     []string{"tunnel", "--no-autoupdate", "--url", "http://192.168.1.50:9090"},
				IsNamed:  false,
			},
		},
		{
			name:       "token implies named cloudflare tunnel",
			provider:   "",
			token:      "eyJhIjoiMTIzIn0=",
			listenAddr: "127.0.0.1:8080",
			lookPath:   foundBin,
			want: tunnelConfig{
				Enabled:  true,
				Provider: "cloudflare",
				Binary:   "/usr/local/bin/cloudflared",
				Args:     []string{"tunnel", "--no-autoupdate", "run", "--token", "eyJhIjoiMTIzIn0="},
				IsNamed:  true,
			},
		},
		{
			name:       "rejects unsupported provider",
			provider:   "ngrok",
			listenAddr: "127.0.0.1:8080",
			lookPath:   foundBin,
			wantErr:    "unsupported --tunnel",
		},
		{
			name:       "rejects none combined with token",
			provider:   "none",
			token:      "tok",
			listenAddr: "127.0.0.1:8080",
			lookPath:   foundBin,
			wantErr:    "cannot be combined",
		},
		{
			name:       "reports missing cloudflared binary",
			provider:   "cloudflare",
			listenAddr: "127.0.0.1:8080",
			lookPath:   missingBin,
			wantErr:    "cloudflared not found in PATH",
		},
		{
			name:       "tailscale serve targets local url",
			provider:   "tailscale",
			listenAddr: "0.0.0.0:8080",
			lookPath:   foundBin,
			want: tunnelConfig{
				Enabled:  true,
				Provider: "tailscale",
				Binary:   "/usr/local/bin/tailscale",
				Args:     []string{"serve", "http://127.0.0.1:8080"},
				IsNamed:  false,
			},
		},
		{
			name:       "rejects tailscale combined with token",
			provider:   "tailscale",
			token:      "tok",
			listenAddr: "127.0.0.1:8080",
			lookPath:   foundBin,
			wantErr:    "cannot be combined",
		},
		{
			name:       "reports missing tailscale binary",
			provider:   "tailscale",
			listenAddr: "127.0.0.1:8080",
			lookPath:   missingBin,
			wantErr:    "tailscale not found in PATH",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveTunnelConfig(tc.provider, tc.token, tc.listenAddr, tc.lookPath)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestExtractQuickTunnelURL(t *testing.T) {
	line := `2026-12-04T12:00:00Z INF |  https://gentle-river-42.trycloudflare.com                                  |`
	if got := extractQuickTunnelURL(line); got != "https://gentle-river-42.trycloudflare.com" {
		t.Fatalf("got %q, want quick tunnel URL", got)
	}
	if got := extractQuickTunnelURL("no tunnel url here"); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestExtractTailscaleURL(t *testing.T) {
	line := "Available within your tailnet: https://mc-host.tail1234.ts.net"
	if got := extractTailscaleURL(line); got != "https://mc-host.tail1234.ts.net" {
		t.Fatalf("got %q, want tailscale URL", got)
	}
	if got := extractTailscaleURL("no url"); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestStartTunnelExitErrorQuotesStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses /bin/sh")
	}
	cfg := tunnelConfig{
		Enabled:  true,
		Provider: "cloudflare",
		Binary:   "/bin/sh",
		Args:     []string{"-c", "echo 'Provided Tunnel token is not valid.' >&2; exit 3"},
		IsNamed:  true,
	}
	errCh, stop, err := startTunnel(context.Background(), cfg, io.Discard, io.Discard, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if err := <-errCh; err == nil || !strings.Contains(err.Error(), "Provided Tunnel token is not valid.") {
		t.Fatalf("tunnel exit error = %v, want the stderr reason", err)
	}
}
