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
	"sync"
)

// tunnelErrorLines is how many stderr lines of the tunnel process an exit error quotes.
const tunnelErrorLines = 2

var (
	quickTunnelURLPattern = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)
	tailscaleURLPattern   = regexp.MustCompile(`https://[a-zA-Z0-9.-]+\.ts\.net(?::[0-9]+)?`)
)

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
	switch p {
	case "cloudflare":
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
	case "tailscale":
		if t != "" {
			return tunnelConfig{}, errors.New("--tunnel tailscale cannot be combined with --tunnel-token")
		}
		bin, err := lookPath("tailscale")
		if err != nil {
			return tunnelConfig{}, errors.New(
				"tailscale not found in PATH (install from https://tailscale.com/download)",
			)
		}
		return tunnelConfig{
			Enabled:  true,
			Provider: "tailscale",
			Binary:   bin,
			Args:     []string{"serve", tunnelTargetURL(listenAddr)},
			IsNamed:  false,
		}, nil
	default:
		return tunnelConfig{}, fmt.Errorf("unsupported --tunnel %q: supported values are none, cloudflare, tailscale", provider)
	}
}

func extractQuickTunnelURL(line string) string {
	return quickTunnelURLPattern.FindString(line)
}

func extractTailscaleURL(line string) string {
	return tailscaleURLPattern.FindString(line)
}

func extractTunnelURL(provider, line string) string {
	switch provider {
	case "cloudflare":
		return extractQuickTunnelURL(line)
	case "tailscale":
		return extractTailscaleURL(line)
	default:
		return ""
	}
}

func startTunnel(
	ctx context.Context,
	cfg tunnelConfig,
	out, stderr io.Writer,
	onURL func(string),
) (<-chan error, func(), error) {
	tunnelCtx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(tunnelCtx, cfg.Binary, cfg.Args...)
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, nil, fmt.Errorf("attach %s stdout: %w", cfg.Provider, err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return nil, nil, fmt.Errorf("attach %s stderr: %w", cfg.Provider, err)
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, nil, fmt.Errorf("start %s tunnel: %w", cfg.Provider, err)
	}

	switch cfg.Provider {
	case "cloudflare":
		if cfg.IsNamed {
			fmt.Fprintln(out, "Cloudflare Named Tunnel starting (cloudflared)…")
		} else {
			fmt.Fprintln(out, "Starting Cloudflare Quick Tunnel (cloudflared)…")
		}
	case "tailscale":
		fmt.Fprintln(out, "Starting Tailscale Serve (tailscale)…")
	}

	errCh := make(chan error, 1)
	go func() {
		var once, connected sync.Once
		// lastLines keeps the last stderr lines of the tunnel process, so an exit
		// error says why: cloudflared prints "Provided Tunnel token is not valid."
		var lastMu sync.Mutex
		var lastLines []string
		scanPipe := func(r io.Reader, isStderr bool) {
			scanner := bufio.NewScanner(r)
			for scanner.Scan() {
				line := scanner.Text()
				if isStderr && strings.TrimSpace(line) != "" {
					lastMu.Lock()
					lastLines = append(lastLines, strings.TrimSpace(line))
					if len(lastLines) > tunnelErrorLines {
						lastLines = lastLines[1:]
					}
					lastMu.Unlock()
				}
				if cfg.IsNamed && strings.Contains(line, "Registered tunnel connection") {
					connected.Do(func() { fmt.Fprintln(out, "Cloudflare Named Tunnel connected.") })
				}
				if !cfg.IsNamed {
					if url := extractTunnelURL(cfg.Provider, line); url != "" {
						once.Do(func() {
							if onURL != nil {
								onURL(url)
							}
							switch cfg.Provider {
							case "cloudflare":
								fmt.Fprintf(out, "Cloudflare Quick Tunnel URL: %s\n", url)
								fmt.Fprintln(
									out,
									"Note: Quick Tunnels are ephemeral and buffer live SSE log streams; use --tunnel-token with a Named Tunnel for a persistent URL and real-time logs.",
								)
							case "tailscale":
								fmt.Fprintf(out, "Tailscale Serve URL: %s\n", url)
							}
						})
					}
				}
				if isStderr && strings.Contains(strings.ToLower(line), " err ") {
					fmt.Fprintf(stderr, "%s: %s\n", cfg.Provider, line)
				}
			}
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			scanPipe(stdoutPipe, false)
		}()
		go func() {
			defer wg.Done()
			scanPipe(stderrPipe, true)
		}()
		wg.Wait()

		waitErr := cmd.Wait()
		if tunnelCtx.Err() != nil {
			errCh <- nil
			return
		}
		if waitErr != nil {
			lastMu.Lock()
			detail := strings.Join(lastLines, " ")
			lastMu.Unlock()
			if detail != "" {
				errCh <- fmt.Errorf("%s tunnel exited: %w: %s", cfg.Provider, waitErr, detail)
				return
			}
			errCh <- fmt.Errorf("%s tunnel exited: %w", cfg.Provider, waitErr)
			return
		}
		errCh <- nil
	}()

	return errCh, cancel, nil
}
