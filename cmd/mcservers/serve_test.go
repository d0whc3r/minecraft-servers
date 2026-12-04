package main

import (
	"errors"
	"net"
	"os"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/standalone"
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
	t.Setenv("MCSERVERS_API_TOKEN", "from-env")
	if got, err := serveToken("", ws); err != nil || got != "from-env" {
		t.Fatalf("environment must win over defaults.env: got %q, %v", got, err)
	}
	if got, err := serveToken("from-flag", ws); err != nil || got != "from-flag" {
		t.Fatalf("--token must win: got %q, %v", got, err)
	}
}
