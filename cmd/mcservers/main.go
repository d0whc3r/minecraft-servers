// Command mcservers manages self-hosted Minecraft servers with Docker Compose.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

var version = "dev"

const usage = `Usage: mcservers [--dir PATH] <command>

  doctor                 Check that Docker and Docker Compose are available
  init --accept-eula      Initialize the workspace after accepting the Minecraft EULA
  catalog list           List official and local profiles
  catalog sync           Download and verify the latest official catalog
  create NAME PROFILE    Create a server from official:ID or local:ID
  start NAME             Start the server and show its connection address
  stop NAME              Stop the server
  restart NAME           Restart the server
  status NAME            Show server status
  logs NAME              Follow server logs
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
	flags := flag.NewFlagSet("mcservers", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", "", "workspace directory (default ~/minecraft-servers)")
	flags.Usage = func() { fmt.Fprintln(flags.Output(), usage) }
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	args = flags.Args()
	if len(args) == 0 || (len(args) == 1 && args[0] == "help") {
		fmt.Fprintln(out, usage)
		return nil
	}

	command, operands := args[0], args[1:]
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
		fmt.Fprintln(out, "Docker and Docker Compose are ready.")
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
	return runWorkspace(ctx, workspaceDir, command, operands, out, stderr)
}

func runWorkspace(ctx context.Context, dir, command string, args []string, out, stderr io.Writer) error {
	switch command {
	case "init":
		return initialize(dir, args, out, stderr)
	case "catalog":
		return runCatalog(ctx, dir, args, out)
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
