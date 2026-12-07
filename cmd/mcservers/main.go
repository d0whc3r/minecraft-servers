// Command mcservers manages self-hosted Minecraft servers with Docker Compose.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/ui"
	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/panelapi"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
	"github.com/d0whc3r/minecraft-servers/internal/tuiadapter"
	"github.com/d0whc3r/minecraft-servers/internal/upgrade"
)

var version = "dev"

const usage = `Usage: mcservers [--dir PATH] [--runtime auto|docker|podman] [command]

Running mcservers with no command launches the interactive TUI.

  doctor                 Check that Docker or Podman with Compose is available
  init --accept-eula      Initialize the workspace after accepting the Minecraft EULA
  catalog list           List official and local profiles
  catalog sync           Download and verify the latest official catalog
  profile <action>       Create, validate, or inspect custom .env profiles (init|validate|show)
  create NAME PROFILE    Create a server from official:ID or local:ID
  start NAME|PROFILE     Start a server (auto-creates from official:ID or matching catalog ID)
  stop NAME              Stop the server
  restart NAME           Restart the server
  status NAME            Show server status
  logs NAME              Follow server logs
  backup [list] [flags] [NAME...] Back up one, several, or --all servers (or list backups)
  restore [flags] [NAME [FILE]]   Restore one, several, or --all servers from backups
  tui [--dump table|json] Launch the interactive terminal UI for this workspace
  serve [start|restart|status|stop|flags] Manage or start the management HTTP API (start/restart/--daemon run in background)
  panel <action> [flags] Deploy/manage the self-hosted web panel in Docker (start|stop|restart|status|logs)
  upgrade [--force]      Download and verify the latest mcservers binary from GitHub Releases
  uninstall [flags]      Remove mcservers binary and shell autocomplete
  completion <action>    Print or manage shell autocomplete (bash|zsh|fish|powershell|install|status|uninstall)
  version                Print the CLI version

The default workspace is ~/minecraft-servers.
Minecraft EULA: https://aka.ms/MinecraftEULA`

var (
	isInteractive    = defaultIsInteractive
	launchTUI        = defaultLaunchTUI
	startServeDaemon = defaultStartServeDaemon
)

func defaultStartServeDaemon(ws standalone.Workspace, exePath string, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
	return ws.StartServeDaemonWithTunnel(exePath, serveArgs, listenAddr, token, providerLabel)
}

func defaultIsInteractive(in io.Reader, out io.Writer) bool {
	inFile, okIn := in.(*os.File)
	outFile, okOut := out.(*os.File)
	return okIn && okOut && isTerminal(inFile) && isTerminal(outFile)
}

func defaultLaunchTUI(svc ui.Service) error {
	p := tea.NewProgram(ui.New(svc))
	_, err := p.Run()
	return err
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		color := os.Getenv("NO_COLOR") == "" && isTerminal(os.Stderr)
		formatError(os.Stderr, err, color)
		os.Exit(exitCode(err))
	}
}

const (
	exitFailure = 1
	exitUsage   = 2

	ansiRed   = "\x1b[1;31m"
	ansiCyan  = "\x1b[36m"
	ansiReset = "\x1b[0m"
)

// exitCode returns exitUsage for a command-line usage error, which the
// commands build as "usage: ..." or "unknown command ...".
func exitCode(err error) int {
	msg := err.Error()
	if strings.HasPrefix(msg, "usage:") || strings.HasPrefix(msg, "unknown command") {
		return exitUsage
	}
	return exitFailure
}

// formatError prints the first line of err after "error:" and indents the
// detail lines below it, so the cause stays readable for a multi-line error.
func formatError(w io.Writer, err error, color bool) {
	paint := func(code, s string) string {
		if !color {
			return s
		}
		return code + s + ansiReset
	}
	lines := strings.Split(strings.TrimSpace(err.Error()), "\n")
	fmt.Fprintln(w, paint(ansiRed, "error:"), lines[0])
	for _, line := range lines[1:] {
		if strings.HasPrefix(line, "hint:") {
			line = paint(ansiCyan, line)
		}
		fmt.Fprintln(w, "  "+line)
	}
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func run(ctx context.Context, args []string, out, stderr io.Writer) error {
	return runWithInput(ctx, args, os.Stdin, out, stderr)
}

func runWithInput(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) error {
	if len(args) > 0 && args[0] == "__complete" {
		return runHiddenComplete(args[1:], out)
	}
	flags := flag.NewFlagSet("mcservers", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", "", "workspace directory (default ~/minecraft-servers)")
	rtFlag := flags.String("runtime", "auto", "container runtime: auto, docker, or podman (default: MCSERVERS_RUNTIME or auto)")
	flags.Usage = func() { fmt.Fprintln(flags.Output(), usage) }
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if err := standalone.SetRuntime(*rtFlag); err != nil {
		return err
	}
	args = flags.Args()
	if len(args) == 1 && args[0] == "help" {
		fmt.Fprintln(out, usage)
		return nil
	}
	if len(args) == 0 {
		if !isInteractive(in, out) {
			fmt.Fprintln(out, usage)
			return nil
		}
		workspaceDir, err := resolveWorkspaceDir(*dir)
		if err != nil {
			return err
		}
		return runTUI(workspaceDir, nil, out, stderr)
	}

	command, operands := args[0], args[1:]
	if command == "completion" {
		return runCompletion(operands, out, stderr)
	}
	if command == "upgrade" {
		workspaceDir, _ := resolveWorkspaceDir(*dir)
		return runUpgrade(ctx, workspaceDir, operands, out, stderr)
	}
	if command == "version" || command == "doctor" {
		if len(operands) != 0 {
			return fmt.Errorf("usage: mcservers %s", command)
		}
		if command == "version" {
			fmt.Fprintln(out, version)
			return nil
		}
		if err := standalone.Doctor(ctx); err != nil {
			return err
		}
		rt, _, _ := standalone.ResolveRuntime()
		fmt.Fprintf(out, "Container runtime (%s) and Compose are ready.\n", rt)
		return nil
	}

	workspaceDir, err := resolveWorkspaceDir(*dir)
	if err != nil {
		return err
	}
	return runWorkspace(ctx, workspaceDir, command, operands, in, out, stderr)
}

func resolveWorkspaceDir(flagDir string) (string, error) {
	if flagDir != "" {
		return flagDir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find default workspace directory: %w", err)
	}
	return filepath.Join(home, "minecraft-servers"), nil
}

func runWorkspace(ctx context.Context, dir, command string, args []string, in io.Reader, out, stderr io.Writer) error {
	switch command {
	case "init":
		return initialize(dir, args, out, stderr)
	case "catalog":
		return runCatalog(ctx, dir, args, out)
	case "profile":
		return runProfile(dir, args, in, out, stderr)
	case "backup":
		return runBackup(ctx, dir, args, in, out, stderr)
	case "restore":
		return runRestore(ctx, dir, args, in, out, stderr)
	case "tui":
		return runTUI(dir, args, out, stderr)
	case "serve":
		return runServe(ctx, dir, args, out, stderr)
	case "panel":
		return runPanel(ctx, dir, args, out, stderr)
	case "uninstall":
		return runUninstall(dir, args, out, stderr)
	case "create":
		if len(args) != 2 {
			return errors.New("usage: mcservers create NAME PROFILE")
		}
		workspace, err := standalone.Open(dir)
		if err != nil {
			return err
		}
		profiles, err := catalog.Open(dir, version)
		if err != nil {
			return err
		}
		profile, err := profiles.Resolve(args[1])
		if err != nil {
			return err
		}
		if err := workspace.Create(args[0], profile); err != nil {
			return err
		}
		fmt.Fprintf(out, "Created %s from %s:%s (%s).\n", args[0], profile.Source, profile.ID, profile.Revision)
		return nil
	case "start", "stop", "restart", "status", "logs":
		if len(args) != 1 {
			if command == "start" {
				return errors.New("usage: mcservers start NAME|PROFILE")
			}
			return fmt.Errorf("usage: mcservers %s NAME", command)
		}
		workspace, err := standalone.Open(dir)
		if err != nil {
			return err
		}
		switch command {
		case "start":
			name, err := ensureStartTarget(dir, workspace, args[0], out)
			if err != nil {
				return err
			}
			return workspace.Start(ctx, name, out)
		case "stop":
			return workspace.Stop(ctx, args[0], out)
		case "restart":
			return workspace.Restart(ctx, args[0], out)
		case "status":
			return workspace.Status(ctx, args[0], out)
		default:
			err := workspace.Logs(ctx, args[0], out)
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
	default:
		return fmt.Errorf("unknown command %q (see mcservers --help)", command)
	}
}

func initialize(dir string, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(stderr)
	accept := flags.Bool("accept-eula", false, "accept the Minecraft EULA")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: mcservers init --accept-eula")
	}
	if !*accept {
		return errors.New("read https://aka.ms/MinecraftEULA, then pass --accept-eula to accept it")
	}
	if err := standalone.Init(dir); err != nil {
		return err
	}
	fmt.Fprintf(out, "Workspace initialized at %s.\n", dir)
	return nil
}

func runCatalog(ctx context.Context, dir string, args []string, out io.Writer) error {
	if len(args) < 1 {
		return errors.New("usage: mcservers catalog list|sync|diff [NAME]|apply NAME")
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return errors.New("usage: mcservers catalog list")
		}
		profiles, err := catalog.Open(dir, version)
		if err != nil {
			return err
		}
		for _, profile := range profiles.List() {
			fmt.Fprintf(out, "%s:%s\t%s\n", profile.Source, profile.ID, profile.Revision)
		}
		return nil
	case "sync":
		if len(args) != 1 {
			return errors.New("usage: mcservers catalog sync")
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			return err
		}
		revision, err := catalog.Sync(ctx, dir)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Official catalog updated to %s.\n", revision)
		if cat, err := catalog.Open(dir, version); err == nil {
			if updates, err := ws.CheckOfficialUpdates(cat); err == nil && len(updates) > 0 {
				names := make([]string, 0, len(updates))
				for _, u := range updates {
					names = append(names, u.ServerName)
				}
				fmt.Fprintf(out, "%d official server(s) have profile updates available: %s\n", len(updates), strings.Join(names, ", "))
				fmt.Fprintln(out, "Run 'mcservers catalog diff' to inspect changes, 'mcservers catalog apply NAME' to update with backup, or press 'u' in 'mcservers tui'.")
			}
		}
		return nil
	case "diff":
		if len(args) > 2 {
			return errors.New("usage: mcservers catalog diff [NAME]")
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			return err
		}
		cat, err := catalog.Open(dir, version)
		if err != nil {
			return err
		}
		updates, err := ws.CheckOfficialUpdates(cat)
		if err != nil {
			return err
		}
		filter := ""
		if len(args) == 2 {
			filter = args[1]
		}
		matched := 0
		for _, u := range updates {
			if filter != "" && u.ServerName != filter {
				continue
			}
			matched++
			fmt.Fprintf(out, "%s (official:%s %s -> %s):\n", u.ServerName, u.ProfileID, u.CurrentRevision, u.LatestRevision)
			for _, ch := range u.Changes {
				switch ch.Kind {
				case "added":
					fmt.Fprintf(out, "  + %s=%s\n", ch.Key, ch.OfficialVal)
				case "removed":
					fmt.Fprintf(out, "  - %s=%s\n", ch.Key, ch.CurrentVal)
				default:
					fmt.Fprintf(out, "  ~ %s: %s -> %s\n", ch.Key, ch.CurrentVal, ch.OfficialVal)
				}
			}
		}
		if matched == 0 {
			if filter != "" {
				fmt.Fprintf(out, "Server %s is already up to date with its official profile.\n", filter)
			} else {
				fmt.Fprintln(out, "All official servers are up to date.")
			}
		}
		return nil
	case "apply":
		if len(args) != 2 {
			return errors.New("usage: mcservers catalog apply NAME")
		}
		ws, err := standalone.Open(dir)
		if err != nil {
			return err
		}
		inst, err := ws.Instance(args[1])
		if err != nil {
			return err
		}
		if inst.ProfileSource != "official" || inst.ProfileID == "" {
			return fmt.Errorf("server %s is not based on an official profile", args[1])
		}
		cat, err := catalog.Open(dir, version)
		if err != nil {
			return err
		}
		official, err := cat.Resolve("official:" + inst.ProfileID)
		if err != nil {
			return err
		}
		_, err = ws.ApplyOfficialUpdate(ctx, args[1], official, out)
		return err
	default:
		return errors.New("usage: mcservers catalog list|sync|diff [NAME]|apply NAME")
	}
}

func ensureStartTarget(dir string, workspace standalone.Workspace, target string, out io.Writer) (string, error) {
	if !strings.Contains(target, ":") {
		if inst, err := workspace.Instance(target); err == nil {
			if inst.ProfileSource == "official" && inst.ProfileID != "" {
				raw, readErr := os.ReadFile(filepath.Join(dir, "servers", target, "profile.env"))
				if readErr != nil {
					return "", fmt.Errorf("read instance profile for %s: %w", target, readErr)
				}
				if err := ensureOfficialLocalProfile(dir, inst.ProfileID, raw, out); err != nil {
					return "", err
				}
			}
			return target, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}

	profiles, err := catalog.Open(dir, version)
	if err != nil {
		return "", err
	}
	profile, err := profiles.Resolve(target)
	if err != nil {
		if strings.Contains(err.Error(), "ambiguous") {
			return "", err
		}
		if strings.Contains(target, ":") {
			return "", err
		}
		return "", fmt.Errorf("server %q does not exist and no catalog profile matches it (run 'mcservers catalog list' or 'mcservers')", target)
	}

	if _, err := workspace.Instance(profile.ID); err == nil {
		if profile.Source == "official" {
			if err := ensureOfficialLocalProfile(dir, profile.ID, profile.Env, out); err != nil {
				return "", err
			}
		}
		return profile.ID, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	if err := workspace.Create(profile.ID, profile); err != nil {
		return "", err
	}
	fmt.Fprintf(out, "Created %s from %s:%s (%s).\n", profile.ID, profile.Source, profile.ID, profile.Revision)
	if profile.Source == "official" {
		if err := ensureOfficialLocalProfile(dir, profile.ID, profile.Env, out); err != nil {
			return "", err
		}
	}
	return profile.ID, nil
}

func ensureOfficialLocalProfile(dir, id string, raw []byte, out io.Writer) error {
	target := filepath.Join(dir, "profiles", id+".env")
	if _, err := os.Lstat(target); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	savedPath, err := catalog.WriteLocalProfile(dir, id, raw, false)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Saved local profile to %s.\n", savedPath)
	return nil
}

func runTUI(dir string, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("tui", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dump := flags.String("dump", "", "print server state as table|json and exit (no TTY)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: mcservers tui [--dump table|json]")
	}
	if *dump != "" {
		workspace, err := standalone.Open(dir)
		if err != nil {
			return err
		}
		svc := tuiadapter.New(workspace)
		if *dump != "table" && *dump != "json" {
			return fmt.Errorf("unknown --dump format %q (use table|json)", *dump)
		}
		servers, err := svc.Snapshot()
		if err != nil {
			return err
		}
		if *dump == "json" {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			return enc.Encode(servers)
		}
		for _, s := range servers {
			state := s.StateLabel()
			if s.Health != "" {
				state += "/" + s.Health
			}
			fmt.Fprintf(out, "%-28s %-20s %-32s %-6s %-7s %s\n",
				s.Name, state, orDash(s.Route), orDash(s.Memory), orDash(s.Version), orDash(s.Status))
		}
		return nil
	}
	svc, err := tuiadapter.OpenOrPending(dir, version)
	if err != nil {
		return err
	}
	return launchTUI(svc)
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

const (
	defaultServeHost = "127.0.0.1"
	defaultServePort = 8080
)

type serveAddrOptions struct {
	Listen    string
	ListenSet bool
	Bind      string
	BindSet   bool
	Port      int
	PortSet   bool
	Global    bool
}

func defaultInterfaceAddrs(name string) ([]net.Addr, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return nil, err
	}
	return iface.Addrs()
}

func resolveBindHost(raw string, lookupIface func(string) ([]net.Addr, error)) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("--bind must not be empty")
	}
	if strings.EqualFold(trimmed, "global") || trimmed == "*" {
		return "0.0.0.0", nil
	}
	if strings.EqualFold(trimmed, "localhost") {
		return "127.0.0.1", nil
	}
	if ip := net.ParseIP(trimmed); ip != nil {
		return trimmed, nil
	}
	addrs, err := lookupIface(trimmed)
	if err != nil {
		return "", fmt.Errorf("bind %q is neither a valid IP address nor a network interface: %w", trimmed, err)
	}
	var fallbackIPv4, fallbackIPv6, linkLocalIPv6 net.IP
	for _, addr := range addrs {
		var ip net.IP
		switch v := addr.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip == nil {
			continue
		}
		if v4 := ip.To4(); v4 != nil {
			if !v4.IsLinkLocalUnicast() {
				return v4.String(), nil
			}
			if fallbackIPv4 == nil {
				fallbackIPv4 = v4
			}
			continue
		}
		if !ip.IsLinkLocalUnicast() {
			if fallbackIPv6 == nil {
				fallbackIPv6 = ip
			}
		} else if linkLocalIPv6 == nil {
			linkLocalIPv6 = ip
		}
	}
	if fallbackIPv4 != nil {
		return fallbackIPv4.String(), nil
	}
	if fallbackIPv6 != nil {
		return fallbackIPv6.String(), nil
	}
	if linkLocalIPv6 != nil {
		return linkLocalIPv6.String(), nil
	}
	return "", fmt.Errorf("network interface %q has no IP addresses", trimmed)
}

func parsePort(portStr string) (int, error) {
	p, err := strconv.Atoi(portStr)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("invalid port %q: must be between 1 and 65535", portStr)
	}
	return p, nil
}

func resolveServeAddr(opts serveAddrOptions, lookupIface func(string) ([]net.Addr, error)) (string, error) {
	if opts.ListenSet && (opts.BindSet || opts.PortSet || opts.Global) {
		return "", errors.New("--listen cannot be combined with --bind, --port, or --global")
	}
	if opts.Global && opts.BindSet {
		return "", errors.New("--global cannot be combined with --bind")
	}
	if opts.ListenSet {
		listen := strings.TrimSpace(opts.Listen)
		host, portStr, err := net.SplitHostPort(listen)
		if err != nil {
			return "", fmt.Errorf("invalid --listen address %q: %w", listen, err)
		}
		if _, err := parsePort(portStr); err != nil {
			return "", fmt.Errorf("invalid --listen address %q: %w", listen, err)
		}
		if host == "" {
			return net.JoinHostPort("", portStr), nil
		}
		resolvedHost, err := resolveBindHost(host, lookupIface)
		if err != nil {
			return "", fmt.Errorf("invalid --listen address %q: %w", listen, err)
		}
		return net.JoinHostPort(resolvedHost, portStr), nil
	}

	if opts.Port < 1 || opts.Port > 65535 {
		return "", fmt.Errorf("invalid --port %d: must be between 1 and 65535", opts.Port)
	}
	host := defaultServeHost
	if opts.Global {
		host = "0.0.0.0"
	} else if opts.BindSet {
		resolved, err := resolveBindHost(opts.Bind, lookupIface)
		if err != nil {
			return "", err
		}
		host = resolved
	}
	return net.JoinHostPort(host, strconv.Itoa(opts.Port)), nil
}

// serveToken picks the API token from --token, then from the workspace (see
// Workspace.ServeToken). It returns "" when none is set, so the caller
// generates a random token.
func serveToken(flagValue string, workspace standalone.Workspace) (string, error) {
	if token := strings.TrimSpace(flagValue); token != "" {
		return token, nil
	}
	return workspace.ServeToken()
}

// serveTunnel picks the tunnel provider from --tunnel, then from the tunnel
// block of workspace.json when it is enabled, and returns it in the values of
// resolveTunnelConfig. The Cloudflare token comes from --tunnel-token, then
// from the workspace (see Workspace.CloudflareTunnelToken). A token without a
// provider means a Named Tunnel. CLOUDFLARE_TUNNEL_TOKEN alone starts a Named
// Tunnel only while workspace.json has no tunnel provider.
func serveTunnel(flagProvider string, providerSet bool, flagToken string, workspace standalone.Workspace) (provider, token string, err error) {
	saved := workspace.Tunnel()
	provider = strings.ToLower(strings.TrimSpace(flagProvider))
	token = strings.TrimSpace(flagToken)
	if !providerSet {
		provider = ""
		if token == "" {
			switch {
			case saved.Enabled && saved.Provider == standalone.TunnelCloudflare:
				return standalone.TunnelCloudflare, "", nil
			case saved.Enabled:
				provider = saved.Provider
			case saved.Provider != "":
				return "", "", nil
			}
		}
	}
	named := provider == standalone.TunnelCloudflareNamed
	if named {
		provider = standalone.TunnelCloudflare
	}
	if token == "" && (provider == "" || provider == standalone.TunnelCloudflare) {
		token = workspace.CloudflareTunnelToken()
		if provider == "" && !providerSet && !saved.Enabled {
			// A disabled block must not start a tunnel from its own token.
			token = strings.TrimSpace(os.Getenv("CLOUDFLARE_TUNNEL_TOKEN"))
		}
	}
	if named && token == "" {
		return "", "", errors.New("--tunnel cloudflare-named needs --tunnel-token, CLOUDFLARE_TUNNEL_TOKEN, or tunnel.cloudflareTunnelToken in workspace.json")
	}
	if provider == "" && token != "" {
		provider = standalone.TunnelCloudflare
	}
	if token != "" {
		if token, err = standalone.ParseCloudflareTunnelToken(token); err != nil {
			return "", "", fmt.Errorf("%w (from --tunnel-token, CLOUDFLARE_TUNNEL_TOKEN, or tunnel.cloudflareTunnelToken in workspace.json)", err)
		}
	}
	return provider, token, nil
}

func runServe(ctx context.Context, dir string, args []string, out, stderr io.Writer) error {
	defaultDaemon := false
	restartExisting := false
	if len(args) > 0 {
		switch args[0] {
		case "status", "stop":
			if len(args) != 1 {
				return fmt.Errorf("usage: mcservers serve %s", args[0])
			}
			workspace, err := standalone.Open(dir)
			if err != nil {
				return err
			}
			if args[0] == "status" {
				state, running, err := workspace.ServeStatus()
				if err != nil {
					return err
				}
				if !running {
					fmt.Fprintln(out, "Management API is not running.")
					return nil
				}
				fmt.Fprintf(out, "Management API running (PID %d)\n", state.PID)
				fmt.Fprintf(out, "URL:          %s\n", state.URL)
				if state.TunnelProvider != "" {
					fmt.Fprintf(out, "Tunnel:       %s\n", state.TunnelProvider)
				}
				if state.TunnelURL != "" {
					fmt.Fprintf(out, "Tunnel URL:   %s\n", state.TunnelURL)
				}
				fmt.Fprintf(out, "Bearer token: %s\n", state.Token)
				fmt.Fprintf(out, "Log file:     %s\n", state.LogFile)
				if !state.StartedAt.IsZero() {
					fmt.Fprintf(out, "Started at:   %s\n", state.StartedAt.Format(time.RFC3339))
				}
				return nil
			}
			state, stopped, err := workspace.StopServe()
			if err != nil {
				return err
			}
			if !stopped {
				fmt.Fprintln(out, "Management API is not running.")
				return nil
			}
			fmt.Fprintf(out, "Stopped management API (PID %d).\n", state.PID)
			return nil
		case "start":
			defaultDaemon = true
			args = args[1:]
		case "restart":
			defaultDaemon = true
			restartExisting = true
			args = args[1:]
		}
	}

	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(stderr)
	listen := flags.String("listen", fmt.Sprintf("%s:%d", defaultServeHost, defaultServePort), "address to listen on (HOST:PORT, e.g. 0.0.0.0:8080; tunnel.listen in workspace.json replaces the default)")
	bind := flags.String("bind", "", `interface name, IP address, or "global" (0.0.0.0)`)
	port := flags.Int("port", defaultServePort, "TCP port to listen on (used with --bind or --global)")
	global := flags.Bool("global", false, "listen on all network interfaces (0.0.0.0)")
	token := flags.String("token", "", "Bearer API token (default: MCSERVERS_API_TOKEN from the environment or defaults.env, else random)")
	cors := flags.String("cors-origin", panelapi.DefaultCORSOrigin, "comma-separated allowed CORS origins")
	tunnel := flags.String("tunnel", "none", "optional HTTPS tunnel provider: none, cloudflare, cloudflare-named, or tailscale (default: tunnel.provider in workspace.json, else none)")
	tunnelToken := flags.String("tunnel-token", "", "Cloudflare Named Tunnel token (default: CLOUDFLARE_TUNNEL_TOKEN, then tunnel.cloudflareTunnelToken in workspace.json; implies --tunnel cloudflare)")
	daemon := flags.Bool("daemon", defaultDaemon, "run the management API in the background")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: mcservers serve [start|restart] [--daemon] [--listen ADDR | --bind IP|IFACE|global | --global] [--port PORT] [--token TOKEN] [--cors-origin URL] [--tunnel none|cloudflare|cloudflare-named|tailscale] [--tunnel-token TOKEN] | status | stop")
	}
	addrOpts := serveAddrOptions{
		Listen: *listen,
		Bind:   *bind,
		Port:   *port,
		Global: *global,
	}
	tunnelSet := false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "listen":
			addrOpts.ListenSet = true
		case "bind":
			addrOpts.BindSet = true
		case "port":
			addrOpts.PortSet = true
		case "tunnel":
			tunnelSet = true
		}
	})
	workspace, err := standalone.Open(dir)
	if err != nil {
		return err
	}
	if saved := workspace.Tunnel().Listen; saved != "" && !addrOpts.ListenSet && !addrOpts.BindSet && !addrOpts.PortSet && !addrOpts.Global {
		addrOpts.Listen, addrOpts.ListenSet = saved, true
	}
	listenAddr, err := resolveServeAddr(addrOpts, defaultInterfaceAddrs)
	if err != nil {
		return err
	}
	tunnelProvider, resolvedTunnelToken, err := serveTunnel(*tunnel, tunnelSet, *tunnelToken, workspace)
	if err != nil {
		return err
	}
	tunnelCfg, err := resolveTunnelConfig(tunnelProvider, resolvedTunnelToken, listenAddr, exec.LookPath)
	if err != nil {
		return err
	}

	apiToken, err := serveToken(*token, workspace)
	if err != nil {
		return err
	}
	generated := false
	if apiToken == "" {
		apiToken, err = panelapi.GenerateToken()
		if err != nil {
			return err
		}
		generated = true
	}

	providerLabel := tunnelCfg.Provider
	if tunnelCfg.IsNamed {
		providerLabel = "cloudflare-named"
	}

	if *daemon {
		if restartExisting {
			if prev, stopped, err := workspace.StopServe(); err != nil {
				return err
			} else if stopped {
				fmt.Fprintf(out, "Stopped management API (PID %d).\n", prev.PID)
			}
		}
		serveArgs := buildServeDaemonArgs(listenAddr, apiToken, *cors, tunnelCfg, resolvedTunnelToken)
		state, err := startServeDaemon(workspace, "", serveArgs, listenAddr, apiToken, providerLabel)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Management API started in background (PID %d) on %s\n", state.PID, state.URL)
		if state.TunnelProvider != "" {
			fmt.Fprintf(out, "Tunnel:       %s\n", state.TunnelProvider)
		}
		if state.TunnelURL != "" {
			fmt.Fprintf(out, "Tunnel URL:   %s\n", state.TunnelURL)
		}
		fmt.Fprintf(out, "Bearer token: %s\n", state.Token)
		fmt.Fprintf(out, "Log file:     %s\n", state.LogFile)
		fmt.Fprintf(out, "Web panel:    %s/minecraft-servers/panel/\n", panelapi.DefaultCORSOrigin)
		fmt.Fprintln(out, "Stop with:    mcservers serve stop")
		return nil
	}

	var origins []string
	for part := range strings.SplitSeq(*cors, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	handler, err := panelapi.New(panelapi.Config{
		Workspace:      workspace,
		Version:        version,
		Token:          apiToken,
		AllowedOrigins: origins,
	})
	if err != nil {
		return err
	}

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	boundAddr := listenAddr
	if _, portStr, splitErr := net.SplitHostPort(listenAddr); splitErr == nil && portStr == "0" {
		boundAddr = ln.Addr().String()
	}

	if err := workspace.SaveServeState(workspace.NewServeState(os.Getpid(), boundAddr, apiToken, providerLabel, "")); err != nil {
		fmt.Fprintln(stderr, "warning: could not write serve state:", err)
	}
	defer func() { _ = workspace.ClearServeState(os.Getpid()) }()

	httpServer := &http.Server{
		Addr:              boundAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(ln)
	}()

	fmt.Fprintf(out, "Management API listening on http://%s\n", boundAddr)
	if generated {
		fmt.Fprintf(out, "Bearer token (generated): %s\n", apiToken)
	}
	fmt.Fprintf(out, "Web panel: %s/minecraft-servers/panel/\n", panelapi.DefaultCORSOrigin)

	var tunnelErrCh <-chan error
	stopTunnel := func() {}
	if tunnelCfg.Enabled {
		var startErr error
		tunnelErrCh, stopTunnel, startErr = startTunnel(ctx, tunnelCfg, out, stderr, func(url string) {
			_ = workspace.UpdateServeTunnelURL(os.Getpid(), url)
		})
		if startErr != nil {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = httpServer.Shutdown(shutdownCtx)
			return startErr
		}
		defer stopTunnel()
	}

	select {
	case <-ctx.Done():
		stopTunnel()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	case err := <-errCh:
		stopTunnel()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case err := <-tunnelErrCh:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		return err
	}
}

func runPanel(ctx context.Context, dir string, args []string, out, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: mcservers panel <start|stop|restart|status|logs> [flags]")
	}
	action, rest := args[0], args[1:]
	workspace, err := standalone.Open(dir)
	if err != nil {
		return err
	}
	switch action {
	case "start", "restart":
		flags := flag.NewFlagSet("panel "+action, flag.ContinueOnError)
		flags.SetOutput(stderr)
		port := flags.Int("port", standalone.DefaultPanelPort, "host port to publish the web panel on")
		bind := flags.String("bind", "", "host IP to bind the web panel to (default: workspace bindAddress)")
		image := flags.String("image", standalone.DefaultPanelImage, "panel container image")
		user := flags.String("user", "admin", "admin username")
		password := flags.String("password", "", "admin password (default: MCPANEL_PASSWORD or auto-generated)")
		publicView := flags.Bool("public-view", true, "allow unauthenticated access to the public server dashboard")
		if err := flags.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if flags.NArg() != 0 {
			return fmt.Errorf("usage: mcservers panel %s [--port PORT] [--bind IP] [--image IMAGE] [--user USER] [--password PASS]", action)
		}
		pass := *password
		if pass == "" {
			pass = os.Getenv("MCPANEL_PASSWORD")
		}
		opts := standalone.PanelOptions{
			Port:        *port,
			BindAddress: *bind,
			Image:       *image,
			User:        *user,
			Password:    pass,
			PublicView:  *publicView,
		}
		if action == "start" {
			return workspace.PanelStart(ctx, opts, out)
		}
		return workspace.PanelRestart(ctx, opts, out)
	case "stop":
		if len(rest) != 0 {
			return errors.New("usage: mcservers panel stop")
		}
		return workspace.PanelStop(ctx, out)
	case "status":
		if len(rest) != 0 {
			return errors.New("usage: mcservers panel status")
		}
		return workspace.PanelStatus(ctx, out)
	case "logs":
		if len(rest) != 0 {
			return errors.New("usage: mcservers panel logs")
		}
		err := workspace.PanelLogs(ctx, out)
		if ctx.Err() != nil {
			return nil
		}
		return err
	default:
		return errors.New("usage: mcservers panel <start|stop|restart|status|logs> [flags]")
	}
}

func buildServeDaemonArgs(listenAddr, apiToken, cors string, tunnelCfg tunnelConfig, resolvedTunnelToken string) []string {
	serveArgs := []string{
		"--listen", listenAddr,
		"--token", apiToken,
		"--cors-origin", cors,
	}
	if tunnelCfg.Enabled {
		serveArgs = append(serveArgs, "--tunnel", tunnelCfg.Provider)
		if resolvedTunnelToken != "" {
			serveArgs = append(serveArgs, "--tunnel-token", resolvedTunnelToken)
		}
	}
	return serveArgs
}

func restartServeAfterUpgrade(dir, exePath string, out, stderr io.Writer) {
	if strings.TrimSpace(dir) == "" {
		return
	}
	workspace, err := standalone.Open(dir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(stderr, "warning: could not inspect workspace for management API restart: %v\n", err)
		}
		return
	}
	prev, running, err := workspace.ServeStatus()
	if err != nil {
		fmt.Fprintf(stderr, "warning: could not check management API status: %v\n", err)
		return
	}
	if !running {
		return
	}
	if _, _, err := workspace.StopServe(); err != nil {
		fmt.Fprintf(stderr, "warning: could not stop running management API (PID %d): %v\n", prev.PID, err)
		return
	}

	addrOpts := serveAddrOptions{Port: defaultServePort}
	if savedListen := strings.TrimSpace(workspace.Tunnel().Listen); savedListen != "" {
		addrOpts.Listen, addrOpts.ListenSet = savedListen, true
	} else if prevListen := strings.TrimSpace(prev.Listen); prevListen != "" {
		addrOpts.Listen, addrOpts.ListenSet = prevListen, true
	}
	listenAddr, err := resolveServeAddr(addrOpts, defaultInterfaceAddrs)
	if err != nil {
		fmt.Fprintf(stderr, "warning: could not resolve management API listen address: %v\n", err)
		return
	}
	tunnelProvider, resolvedTunnelToken, err := serveTunnel("none", false, "", workspace)
	if err != nil {
		fmt.Fprintf(stderr, "warning: could not resolve saved tunnel config: %v\n", err)
		return
	}
	tunnelCfg, err := resolveTunnelConfig(tunnelProvider, resolvedTunnelToken, listenAddr, exec.LookPath)
	if err != nil {
		fmt.Fprintf(stderr, "warning: could not configure saved tunnel: %v\n", err)
		return
	}
	apiToken, err := serveToken("", workspace)
	if err != nil {
		fmt.Fprintf(stderr, "warning: could not load management API token: %v\n", err)
		return
	}
	if apiToken == "" {
		apiToken = prev.Token
	}
	if apiToken == "" {
		apiToken, err = panelapi.GenerateToken()
		if err != nil {
			fmt.Fprintf(stderr, "warning: could not generate management API token: %v\n", err)
			return
		}
	}
	providerLabel := tunnelCfg.Provider
	if tunnelCfg.IsNamed {
		providerLabel = standalone.TunnelCloudflareNamed
	}

	serveArgs := buildServeDaemonArgs(listenAddr, apiToken, panelapi.DefaultCORSOrigin, tunnelCfg, resolvedTunnelToken)
	state, err := startServeDaemon(workspace, exePath, serveArgs, listenAddr, apiToken, providerLabel)
	if err != nil {
		fmt.Fprintf(stderr, "warning: upgraded mcservers, but restarting management API failed: %v\n", err)
		return
	}
	fmt.Fprintf(out, "Restarted management API (PID %d) on %s\n", state.PID, state.URL)
	if state.TunnelURL != "" {
		fmt.Fprintf(out, "Tunnel URL:   %s\n", state.TunnelURL)
	}
}

func runUpgrade(ctx context.Context, dir string, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	flags.SetOutput(stderr)
	force := flags.Bool("force", false, "re-download and replace even if already on the target version")
	target := flags.String("version", "", "install a specific release tag (default: latest)")
	noCompletion := flags.Bool("no-completion", false, "skip automatic shell autocomplete verification and installation")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: mcservers upgrade [--force] [--version TAG] [--no-completion]")
	}
	res, err := upgrade.Run(ctx, upgrade.Options{
		CurrentVersion: version,
		TargetVersion:  *target,
		Force:          *force,
	})
	if err != nil {
		return err
	}
	if !res.Updated {
		fmt.Fprintf(out, "mcservers is already up to date (%s).\n", res.Tag)
	} else {
		fmt.Fprintf(out, "Upgraded mcservers to %s (%s).\n", res.Tag, res.Path)
		restartServeAfterUpgrade(dir, res.Path, out, stderr)
	}
	if !*noCompletion {
		ensureShellCompletionAfterUpgrade(out, stderr)
	}
	return nil
}
