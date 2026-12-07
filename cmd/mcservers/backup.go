package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

const backupUsage = `Usage:
  mcservers backup [flags] NAME [NAME...]   Back up one or more servers
  mcservers backup --all [flags]            Back up all configured servers
  mcservers backup list [NAME...]           List existing backups

Flags:
  --all          Back up all configured servers in the workspace
  --stop         Stop running servers before backup and restart them afterwards
  -y, --yes      Skip the confirmation prompt`

const restoreUsage = `Usage:
  mcservers restore [flags] NAME [FILE]       Restore one server (interactive picker if FILE omitted)
  mcservers restore --latest [flags] NAME...  Restore the latest backup for one or more servers
  mcservers restore --all [flags]             Restore the latest backup for all servers with backups

Flags:
  --all          Restore all servers that have backups (uses each server's latest backup)
  --latest       Restore the most recent backup for each target server
  --stop         Stop running servers before restore and restart them afterwards
  -y, --yes      Skip the confirmation prompt`

var (
	backupContainerStates = func(ctx context.Context, ws standalone.Workspace) (map[string]standalone.ContainerInfo, error) {
		return ws.ContainerStates(ctx)
	}
	backupStopServer = func(ctx context.Context, ws standalone.Workspace, name string, out io.Writer) error {
		return ws.Stop(ctx, name, out)
	}
	backupStartServer = func(ctx context.Context, ws standalone.Workspace, name string, out io.Writer) error {
		return ws.Start(ctx, name, out)
	}
)

type backupPlanItem struct {
	Name        string
	State       string
	Running     bool
	DataSize    int64
	BackupCount int
	Latest      *standalone.BackupInfo
}

type restorePlanItem struct {
	Name        string
	State       string
	Running     bool
	DataSize    int64
	Archive     standalone.BackupInfo
	Checksum    standalone.ChecksumStatus
	ChecksumErr error
}

func runBackup(ctx context.Context, dir string, args []string, in io.Reader, out, stderr io.Writer) error {
	if len(args) > 0 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(out, backupUsage)
		return nil
	}
	if len(args) > 0 && (args[0] == "list" || args[0] == "ls") {
		return runBackupList(dir, args[1:], out, stderr)
	}

	flags := flag.NewFlagSet("backup", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(flags.Output(), backupUsage) }
	all := flags.Bool("all", false, "back up all configured servers")
	stop := flags.Bool("stop", false, "stop running servers before backup and restart afterwards")
	yes := flags.Bool("yes", false, "skip confirmation prompt")
	yesShort := flags.Bool("y", false, "skip confirmation prompt")

	reordered := reorderBoolFlags(args, map[string]bool{
		"--all": true, "-all": true,
		"--stop": true, "-stop": true,
		"--yes": true, "-yes": true, "-y": true,
		"--help": true, "-h": true, "-help": true,
	})
	if err := flags.Parse(reordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ws, err := standalone.Open(dir)
	if err != nil {
		return err
	}
	targets, err := resolveServerTargets(ws, flags.Args(), *all, "usage: mcservers backup [--all] [--stop] [--yes] [NAME...]")
	if err != nil {
		return err
	}

	states, stateErr := backupContainerStates(ctx, ws)
	if stateErr != nil {
		states = map[string]standalone.ContainerInfo{}
	}

	plan := make([]backupPlanItem, 0, len(targets))
	var totalData int64
	var runningNames []string
	for _, inst := range targets {
		dataSize, err := ws.ServerDataSize(inst.Name)
		if err != nil {
			return fmt.Errorf("inspect data size for %s: %w", inst.Name, err)
		}
		existing, err := ws.ListBackups(inst.Name)
		if err != nil {
			return fmt.Errorf("list backups for %s: %w", inst.Name, err)
		}
		st := states[inst.Name]
		running := isContainerRunning(st.State)
		stateLabel := st.State
		if stateLabel == "" {
			stateLabel = "stopped"
		}
		item := backupPlanItem{
			Name:        inst.Name,
			State:       stateLabel,
			Running:     running,
			DataSize:    dataSize,
			BackupCount: len(existing),
		}
		if len(existing) > 0 {
			latest := existing[0]
			item.Latest = &latest
		}
		plan = append(plan, item)
		totalData += dataSize
		if running {
			runningNames = append(runningNames, inst.Name)
		}
	}

	printBackupPlan(out, plan, totalData, runningNames, *stop)

	reader := bufio.NewReader(in)
	if err := confirmPrompt(in, reader, out, *yes || *yesShort, "Proceed with backup?"); err != nil {
		return err
	}

	var failed []string
	succeeded := 0
	for _, item := range plan {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Fprintf(out, "\nBacking up %s...\n", item.Name)
		if item.Running && *stop {
			fmt.Fprintf(out, "Stopping %s before backup...\n", item.Name)
			if err := backupStopServer(ctx, ws, item.Name, out); err != nil {
				fmt.Fprintf(stderr, "error: stop %s before backup: %v\n", item.Name, err)
				failed = append(failed, item.Name)
				continue
			}
		}
		info, backupErr := ws.Backup(ctx, item.Name, out)
		if item.Running && *stop {
			fmt.Fprintf(out, "Restarting %s...\n", item.Name)
			if startErr := backupStartServer(ctx, ws, item.Name, out); startErr != nil {
				fmt.Fprintf(stderr, "error: restart %s after backup: %v\n", item.Name, startErr)
				if backupErr == nil {
					backupErr = fmt.Errorf("restart after backup: %w", startErr)
				}
			}
		}
		if backupErr != nil {
			fmt.Fprintf(stderr, "error: backup %s: %v\n", item.Name, backupErr)
			failed = append(failed, item.Name)
			continue
		}
		succeeded++
		fmt.Fprintf(out, "  Archive: %s (%s)\n", info.File, standalone.FormatBytes(info.SizeBytes))
	}

	if len(failed) > 0 {
		return fmt.Errorf("backup completed with %d failure(s) (%s); %d succeeded", len(failed), strings.Join(failed, ", "), succeeded)
	}
	fmt.Fprintf(out, "\nBackup complete: %d server(s) backed up.\n", succeeded)
	return nil
}

func runBackupList(dir string, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("backup list", flag.ContinueOnError)
	flags.SetOutput(stderr)
	all := flags.Bool("all", false, "list backups for all servers")
	reordered := reorderBoolFlags(args, map[string]bool{
		"--all": true, "-all": true,
		"--help": true, "-h": true, "-help": true,
	})
	if err := flags.Parse(reordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ws, err := standalone.Open(dir)
	if err != nil {
		return err
	}
	listAll := *all || flags.NArg() == 0
	targets, err := resolveServerTargets(ws, flags.Args(), listAll, "usage: mcservers backup list [NAME...]")
	if err != nil {
		return err
	}

	for i, inst := range targets {
		if i > 0 {
			fmt.Fprintln(out)
		}
		list, err := ws.ListBackups(inst.Name)
		if err != nil {
			return fmt.Errorf("list backups for %s: %w", inst.Name, err)
		}
		fmt.Fprintf(out, "%s (%d backup(s)):\n", inst.Name, len(list))
		if len(list) == 0 {
			fmt.Fprintln(out, "  (no backups)")
			continue
		}
		for _, b := range list {
			sum := "no sha256"
			if b.HasChecksum {
				sum = "sha256"
			}
			fmt.Fprintf(out, "  %-42s %10s  %s  [%s]\n",
				b.File,
				standalone.FormatBytes(b.SizeBytes),
				b.Modified.UTC().Format("2006-01-02 15:04:05 UTC"),
				sum,
			)
		}
	}
	return nil
}

func runRestore(ctx context.Context, dir string, args []string, in io.Reader, out, stderr io.Writer) error {
	if len(args) > 0 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(out, restoreUsage)
		return nil
	}

	flags := flag.NewFlagSet("restore", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(flags.Output(), restoreUsage) }
	all := flags.Bool("all", false, "restore all servers that have backups (uses latest backup)")
	latest := flags.Bool("latest", false, "restore the most recent backup for each target server")
	stop := flags.Bool("stop", false, "stop running servers before restore and restart afterwards")
	yes := flags.Bool("yes", false, "skip confirmation prompt")
	yesShort := flags.Bool("y", false, "skip confirmation prompt")

	reordered := reorderBoolFlags(args, map[string]bool{
		"--all": true, "-all": true,
		"--latest": true, "-latest": true,
		"--stop": true, "-stop": true,
		"--yes": true, "-yes": true, "-y": true,
		"--help": true, "-h": true, "-help": true,
	})
	if err := flags.Parse(reordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ws, err := standalone.Open(dir)
	if err != nil {
		return err
	}

	reader := bufio.NewReader(in)
	pos := flags.Args()

	type selection struct {
		server string
		file   string // empty means latest or interactive pick
	}
	var selections []selection

	switch {
	case *all:
		if len(pos) > 0 {
			return errors.New("--all cannot be combined with explicit server names")
		}
		instances, err := ws.ListInstances()
		if err != nil {
			return err
		}
		if len(instances) == 0 {
			return errors.New("no servers configured in workspace")
		}
		for _, inst := range instances {
			list, err := ws.ListBackups(inst.Name)
			if err != nil {
				return fmt.Errorf("list backups for %s: %w", inst.Name, err)
			}
			if len(list) == 0 {
				continue
			}
			selections = append(selections, selection{server: inst.Name, file: list[0].File})
		}
		if len(selections) == 0 {
			return errors.New("no backups found for any server in workspace")
		}

	case *latest:
		targets, err := resolveServerTargets(ws, pos, false, "usage: mcservers restore --latest [--stop] [--yes] NAME [NAME...]")
		if err != nil {
			return err
		}
		for _, inst := range targets {
			list, err := ws.ListBackups(inst.Name)
			if err != nil {
				return fmt.Errorf("list backups for %s: %w", inst.Name, err)
			}
			if len(list) == 0 {
				return fmt.Errorf("server %s has no backups to restore", inst.Name)
			}
			selections = append(selections, selection{server: inst.Name, file: list[0].File})
		}

	default:
		if len(pos) == 0 {
			return errors.New("usage: mcservers restore [--all | --latest] [--stop] [--yes] [NAME [BACKUP_FILE]]")
		}
		if len(pos) == 2 && !strings.Contains(pos[0], ",") && strings.HasSuffix(pos[1], ".tar.gz") {
			if _, err := ws.Instance(pos[0]); err != nil {
				return err
			}
			selections = []selection{{server: pos[0], file: pos[1]}}
		} else if len(pos) == 1 && !strings.Contains(pos[0], ",") {
			if _, err := ws.Instance(pos[0]); err != nil {
				return err
			}
			list, err := ws.ListBackups(pos[0])
			if err != nil {
				return fmt.Errorf("list backups for %s: %w", pos[0], err)
			}
			if len(list) == 0 {
				return fmt.Errorf("server %s has no backups to restore", pos[0])
			}
			if !isInteractive(in, out) {
				return fmt.Errorf("backup file required for %s in non-interactive mode (pass a filename or --latest)", pos[0])
			}
			chosen, err := promptBackupChoice(reader, out, pos[0], list)
			if err != nil {
				return err
			}
			selections = []selection{{server: pos[0], file: chosen.File}}
		} else {
			return errors.New("usage: mcservers restore NAME BACKUP_FILE, or pass --latest for multiple servers")
		}
	}

	states, stateErr := backupContainerStates(ctx, ws)
	if stateErr != nil {
		states = map[string]standalone.ContainerInfo{}
	}

	plan := make([]restorePlanItem, 0, len(selections))
	var runningNames []string
	for _, sel := range selections {
		archivePath, err := ws.BackupFilePath(sel.server, sel.file)
		if err != nil {
			return fmt.Errorf("backup %s for %s: %w", sel.file, sel.server, err)
		}
		list, err := ws.ListBackups(sel.server)
		if err != nil {
			return err
		}
		var info standalone.BackupInfo
		found := false
		for _, b := range list {
			if b.File == sel.file {
				info = b
				found = true
				break
			}
		}
		if !found {
			info = standalone.BackupInfo{File: sel.file, Path: archivePath}
		}
		status, sumErr := ws.VerifyBackupChecksum(sel.server, sel.file)
		if sumErr != nil {
			return fmt.Errorf("server %s: %w", sel.server, sumErr)
		}
		dataSize, err := ws.ServerDataSize(sel.server)
		if err != nil {
			return fmt.Errorf("inspect data size for %s: %w", sel.server, err)
		}
		st := states[sel.server]
		running := isContainerRunning(st.State)
		stateLabel := st.State
		if stateLabel == "" {
			stateLabel = "stopped"
		}
		if running {
			runningNames = append(runningNames, sel.server)
		}
		plan = append(plan, restorePlanItem{
			Name:        sel.server,
			State:       stateLabel,
			Running:     running,
			DataSize:    dataSize,
			Archive:     info,
			Checksum:    status,
			ChecksumErr: sumErr,
		})
	}

	if len(runningNames) > 0 && !*stop {
		return fmt.Errorf("cannot restore running server(s) (%s); stop them first or pass --stop", strings.Join(runningNames, ", "))
	}

	printRestorePlan(out, plan, runningNames, *stop)

	if err := confirmPrompt(in, reader, out, *yes || *yesShort, "Proceed with restore?"); err != nil {
		return err
	}

	var failed []string
	succeeded := 0
	for _, item := range plan {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Fprintf(out, "\nRestoring %s from %s...\n", item.Name, item.Archive.File)
		if item.Running && *stop {
			fmt.Fprintf(out, "Stopping %s before restore...\n", item.Name)
			if err := backupStopServer(ctx, ws, item.Name, out); err != nil {
				fmt.Fprintf(stderr, "error: stop %s before restore: %v\n", item.Name, err)
				failed = append(failed, item.Name)
				continue
			}
		}
		restoreErr := ws.RestoreBackup(ctx, item.Name, item.Archive.File, out)
		if item.Running && *stop {
			fmt.Fprintf(out, "Restarting %s...\n", item.Name)
			if startErr := backupStartServer(ctx, ws, item.Name, out); startErr != nil {
				fmt.Fprintf(stderr, "error: restart %s after restore: %v\n", item.Name, startErr)
				if restoreErr == nil {
					restoreErr = fmt.Errorf("restart after restore: %w", startErr)
				}
			}
		}
		if restoreErr != nil {
			fmt.Fprintf(stderr, "error: restore %s: %v\n", item.Name, restoreErr)
			failed = append(failed, item.Name)
			continue
		}
		succeeded++
	}

	if len(failed) > 0 {
		return fmt.Errorf("restore completed with %d failure(s) (%s); %d succeeded", len(failed), strings.Join(failed, ", "), succeeded)
	}
	fmt.Fprintf(out, "\nRestore complete: %d server(s) restored.\n", succeeded)
	return nil
}

func resolveServerTargets(ws standalone.Workspace, rawArgs []string, all bool, usageMsg string) ([]standalone.Instance, error) {
	if all {
		if len(rawArgs) > 0 {
			return nil, errors.New("--all cannot be combined with explicit server names")
		}
		instances, err := ws.ListInstances()
		if err != nil {
			return nil, err
		}
		if len(instances) == 0 {
			return nil, errors.New("no servers configured in workspace")
		}
		return instances, nil
	}
	if len(rawArgs) == 0 {
		return nil, errors.New(usageMsg)
	}
	seen := make(map[string]bool)
	var out []standalone.Instance
	for _, arg := range rawArgs {
		for part := range strings.SplitSeq(arg, ",") {
			name := strings.TrimSpace(part)
			if name == "" {
				continue
			}
			if seen[name] {
				continue
			}
			seen[name] = true
			inst, err := ws.Instance(name)
			if err != nil {
				return nil, fmt.Errorf("server %q not found: %w", name, err)
			}
			out = append(out, inst)
		}
	}
	if len(out) == 0 {
		return nil, errors.New(usageMsg)
	}
	return out, nil
}

func reorderBoolFlags(args []string, known map[string]bool) []string {
	var flagsPart, posPart []string
	afterDash := false
	for _, arg := range args {
		if afterDash {
			posPart = append(posPart, arg)
			continue
		}
		if arg == "--" {
			afterDash = true
			posPart = append(posPart, arg)
			continue
		}
		if known[arg] || strings.HasPrefix(arg, "--all=") || strings.HasPrefix(arg, "--yes=") || strings.HasPrefix(arg, "--stop=") || strings.HasPrefix(arg, "--latest=") {
			flagsPart = append(flagsPart, arg)
		} else {
			posPart = append(posPart, arg)
		}
	}
	return append(flagsPart, posPart...)
}

func isContainerRunning(state string) bool {
	return state == "running" || state == "restarting"
}

func printBackupPlan(out io.Writer, plan []backupPlanItem, totalData int64, runningNames []string, stop bool) {
	fmt.Fprintf(out, "Backup summary (%d server(s)):\n", len(plan))
	for _, item := range plan {
		latestInfo := "none"
		if item.Latest != nil {
			latestInfo = fmt.Sprintf("%s (%s)", item.Latest.File, standalone.FormatBytes(item.Latest.SizeBytes))
		}
		fmt.Fprintf(out, "  - %-20s [%-8s] data: %-10s backups: %d (latest: %s)\n",
			item.Name, item.State, standalone.FormatBytes(item.DataSize), item.BackupCount, latestInfo)
	}
	fmt.Fprintf(out, "Total world data size: %s\n", standalone.FormatBytes(totalData))
	if len(runningNames) > 0 {
		if stop {
			fmt.Fprintf(out, "Note: %d running server(s) will be stopped before backup and restarted afterwards: %s\n",
				len(runningNames), strings.Join(runningNames, ", "))
		} else {
			fmt.Fprintf(out, "Warning: %d server(s) are currently running (%s). Live backups may capture inconsistent world state; stop them first or pass --stop.\n",
				len(runningNames), strings.Join(runningNames, ", "))
		}
	}
}

func printRestorePlan(out io.Writer, plan []restorePlanItem, runningNames []string, stop bool) {
	fmt.Fprintf(out, "Restore summary (%d server(s)):\n", len(plan))
	for _, item := range plan {
		sumLabel := "missing (.sha256 not found)"
		if item.Checksum == standalone.ChecksumValid {
			sumLabel = "verified (sha256)"
		}
		fmt.Fprintf(out, "  - %s [%s]\n", item.Name, item.State)
		fmt.Fprintf(out, "      Archive:  %s (%s, %s)\n",
			item.Archive.File,
			standalone.FormatBytes(item.Archive.SizeBytes),
			item.Archive.Modified.UTC().Format("2006-01-02 15:04:05 UTC"),
		)
		fmt.Fprintf(out, "      Checksum: %s\n", sumLabel)
		fmt.Fprintf(out, "      Current:  %s in data/ (will be replaced)\n", standalone.FormatBytes(item.DataSize))
	}
	if len(runningNames) > 0 && stop {
		fmt.Fprintf(out, "Note: %d running server(s) will be stopped before restore and restarted afterwards: %s\n",
			len(runningNames), strings.Join(runningNames, ", "))
	}
	fmt.Fprintln(out, "WARNING: Restoring will permanently replace all current world data for the listed server(s).")
}

func confirmPrompt(rawIn io.Reader, reader *bufio.Reader, out io.Writer, yes bool, prompt string) error {
	if yes {
		return nil
	}
	if !isInteractive(rawIn, out) {
		return errors.New("confirmation required in non-interactive mode (pass --yes to proceed)")
	}
	fmt.Fprintf(out, "%s [y/N]: ", prompt)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	if ans != "y" && ans != "yes" {
		return errors.New("operation cancelled")
	}
	return nil
}

func promptBackupChoice(reader *bufio.Reader, out io.Writer, server string, list []standalone.BackupInfo) (standalone.BackupInfo, error) {
	fmt.Fprintf(out, "Available backups for %s:\n", server)
	for i, b := range list {
		sum := "no sha256"
		if b.HasChecksum {
			sum = "sha256"
		}
		fmt.Fprintf(out, "  %d) %-42s %10s  %s  [%s]\n",
			i+1,
			b.File,
			standalone.FormatBytes(b.SizeBytes),
			b.Modified.UTC().Format("2006-01-02 15:04:05 UTC"),
			sum,
		)
	}
	fmt.Fprintf(out, "Select backup [1-%d] (default 1): ", len(list))
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return standalone.BackupInfo{}, err
	}
	choice := strings.TrimSpace(line)
	if choice == "" {
		return list[0], nil
	}
	idx, err := strconv.Atoi(choice)
	if err != nil || idx < 1 || idx > len(list) {
		return standalone.BackupInfo{}, fmt.Errorf("invalid backup selection %q (expected 1-%d)", choice, len(list))
	}
	return list[idx-1], nil
}
