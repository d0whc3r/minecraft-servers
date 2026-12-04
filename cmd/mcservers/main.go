// Command mcservers manages self-hosted Minecraft servers with Docker Compose.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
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

const usage = `Usage: mcservers [--dir PATH] [--runtime auto|docker|podman] <command>

  doctor                 Check that Docker or Podman with Compose is available
  init --accept-eula      Initialize the workspace after accepting the Minecraft EULA
  catalog list           List official and local profiles
  catalog sync           Download and verify the latest official catalog
  profile <action>       Create, validate, or inspect custom .env profiles (init|validate|show)
  create NAME PROFILE    Create a server from official:ID or local:ID
  start NAME             Start the server and show its connection address
  stop NAME              Stop the server
  restart NAME           Restart the server
  status NAME            Show server status
  logs NAME              Follow server logs
  tui [--dump table|json] Launch the interactive terminal UI for this workspace
  serve [flags]          Start the management HTTP API for the web panel
  panel <action> [flags] Deploy/manage the self-hosted web panel in Docker (start|stop|restart|status|logs)
  upgrade [--force]      Download and verify the latest mcservers binary from GitHub Releases
  version                Print the CLI version

The default workspace is ~/minecraft-servers.
Minecraft EULA: https://aka.ms/MinecraftEULA`

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, stderr io.Writer) error {
	return runWithInput(ctx, args, os.Stdin, out, stderr)
}

func runWithInput(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) error {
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
	if len(args) == 0 || (len(args) == 1 && args[0] == "help") {
		fmt.Fprintln(out, usage)
		return nil
	}

	command, operands := args[0], args[1:]
	if command == "upgrade" {
		return runUpgrade(ctx, operands, out, stderr)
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

	workspaceDir := *dir
	if workspaceDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("find default workspace directory: %w", err)
		}
		workspaceDir = filepath.Join(home, "minecraft-servers")
	}
	return runWorkspace(ctx, workspaceDir, command, operands, in, out, stderr)
}

func runWorkspace(ctx context.Context, dir, command string, args []string, in io.Reader, out, stderr io.Writer) error {
	switch command {
	case "init":
		return initialize(dir, args, out, stderr)
	case "catalog":
		return runCatalog(ctx, dir, args, out)
	case "profile":
		return runProfile(dir, args, in, out, stderr)
	case "tui":
		return runTUI(dir, args, out, stderr)
	case "serve":
		return runServe(ctx, dir, args, out, stderr)
	case "panel":
		return runPanel(ctx, dir, args, out, stderr)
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
			return fmt.Errorf("usage: mcservers %s NAME", command)
		}
		workspace, err := standalone.Open(dir)
		if err != nil {
			return err
		}
		switch command {
		case "start":
			return workspace.Start(ctx, args[0], out)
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
	if len(args) != 1 {
		return errors.New("usage: mcservers catalog list|sync")
	}
	switch args[0] {
	case "list":
		profiles, err := catalog.Open(dir, version)
		if err != nil {
			return err
		}
		for _, profile := range profiles.List() {
			fmt.Fprintf(out, "%s:%s\t%s\n", profile.Source, profile.ID, profile.Revision)
		}
		return nil
	case "sync":
		if _, err := standalone.Open(dir); err != nil {
			return err
		}
		revision, err := catalog.Sync(ctx, dir)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Official catalog updated to %s.\n", revision)
		return nil
	default:
		return errors.New("usage: mcservers catalog list|sync")
	}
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
	workspace, err := standalone.Open(dir)
	if err != nil {
		return err
	}
	svc := tuiadapter.New(workspace)
	if *dump != "" {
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
	p := tea.NewProgram(ui.New(svc))
	_, err = p.Run()
	return err
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func runServe(ctx context.Context, dir string, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(stderr)
	listen := flags.String("listen", "127.0.0.1:8080", "address to listen on")
	token := flags.String("token", "", "Bearer API token (default: MCSERVERS_API_TOKEN or random)")
	cors := flags.String("cors-origin", panelapi.DefaultCORSOrigin, "comma-separated allowed CORS origins")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: mcservers serve [--listen ADDR] [--token TOKEN] [--cors-origin URL]")
	}
	workspace, err := standalone.Open(dir)
	if err != nil {
		return err
	}

	apiToken := strings.TrimSpace(*token)
	if apiToken == "" {
		apiToken = strings.TrimSpace(os.Getenv("MCSERVERS_API_TOKEN"))
	}
	generated := false
	if apiToken == "" {
		apiToken, err = panelapi.GenerateToken()
		if err != nil {
			return err
		}
		generated = true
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

	httpServer := &http.Server{
		Addr:              *listen,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.ListenAndServe()
	}()

	fmt.Fprintf(out, "Management API listening on http://%s\n", *listen)
	if generated {
		fmt.Fprintf(out, "Bearer token (generated): %s\n", apiToken)
	}
	fmt.Fprintf(out, "Web panel: %s/minecraft-servers/panel/\n", panelapi.DefaultCORSOrigin)

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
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

func runUpgrade(ctx context.Context, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	flags.SetOutput(stderr)
	force := flags.Bool("force", false, "re-download and replace even if already on the target version")
	target := flags.String("version", "", "install a specific release tag (default: latest)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: mcservers upgrade [--force] [--version TAG]")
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
		return nil
	}
	fmt.Fprintf(out, "Upgraded mcservers to %s (%s).\n", res.Tag, res.Path)
	return nil
}
