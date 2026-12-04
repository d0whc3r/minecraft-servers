package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"regexp"
	"strings"
)

var quickTunnelURLPattern = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)

type tunnelConfig struct {
	Enabled  bool
	Provider string
	Binary   string
	Args     []string
	IsNamed  bool
}

func tunnelTargetURL(listenAddr string) string {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "http://" + listenAddr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func resolveTunnelConfig(
	provider, token, listenAddr string,
	lookPath func(string) (string, error),
) (tunnelConfig, error) {
	p := strings.ToLower(strings.TrimSpace(provider))
	t := strings.TrimSpace(token)

	if p == "" && t == "" {
		return tunnelConfig{}, nil
	}
	if p == "none" {
		if t != "" {
			return tunnelConfig{}, errors.New("--tunnel none cannot be combined with --tunnel-token")
		}
		return tunnelConfig{}, nil
	}
	if p == "" {
		p = "cloudflare"
	}
	if p != "cloudflare" {
		return tunnelConfig{}, fmt.Errorf("unsupported --tunnel %q: supported values are none, cloudflare", provider)
	}
	bin, err := lookPath("cloudflared")
	if err != nil {
		return tunnelConfig{}, errors.New(
			"cloudflared not found in PATH (install from https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/)",
		)
	}
	if t != "" {
		return tunnelConfig{
			Enabled:  true,
			Provider: "cloudflare",
			Binary:   bin,
			Args:     []string{"tunnel", "--no-autoupdate", "run", "--token", t},
			IsNamed:  true,
		}, nil
	}
	return tunnelConfig{
		Enabled:  true,
		Provider: "cloudflare",
		Binary:   bin,
		Args:     []string{"tunnel", "--no-autoupdate", "--url", tunnelTargetURL(listenAddr)},
		IsNamed:  false,
	}, nil
}

func extractQuickTunnelURL(line string) string {
	return quickTunnelURLPattern.FindString(line)
}

func startCloudflareTunnel(
	ctx context.Context,
	cfg tunnelConfig,
	out, stderr io.Writer,
) (<-chan error, func(), error) {
	tunnelCtx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(tunnelCtx, cfg.Binary, cfg.Args...)
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return nil, nil, fmt.Errorf("attach cloudflared stderr: %w", err)
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, nil, fmt.Errorf("start cloudflared: %w", err)
	}
	if cfg.IsNamed {
		fmt.Fprintln(out, "Cloudflare Named Tunnel started (cloudflared).")
	} else {
		fmt.Fprintln(out, "Starting Cloudflare Quick Tunnel (cloudflared)…")
	}

	errCh := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(stderrPipe)
		announced := false
		for scanner.Scan() {
			line := scanner.Text()
			if !cfg.IsNamed && !announced {
				if url := extractQuickTunnelURL(line); url != "" {
					announced = true
					fmt.Fprintf(out, "Cloudflare Quick Tunnel URL: %s\n", url)
					fmt.Fprintln(
						out,
						"Note: Quick Tunnels are ephemeral and buffer live SSE log streams; use --tunnel-token with a Named Tunnel for a persistent URL and real-time logs.",
					)
				}
			}
			if strings.Contains(strings.ToLower(line), " err ") {
				fmt.Fprintln(stderr, "cloudflared:", line)
			}
		}
		waitErr := cmd.Wait()
		if tunnelCtx.Err() != nil {
			errCh <- nil
			return
		}
		if waitErr != nil {
			errCh <- fmt.Errorf("cloudflared exited: %w", waitErr)
			return
		}
		errCh <- nil
	}()

	return errCh, cancel, nil
}
