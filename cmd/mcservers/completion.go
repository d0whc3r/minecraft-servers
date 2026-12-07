package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

const (
	completeDirectiveDefault = ":default"
	completeDirectiveFiles   = ":files"
	completeDirectiveDirs    = ":dirs"
)

type completionItem struct {
	Value string
	Desc  string
}

type completionSpec struct {
	Flags     []completionItem
	FlagValue map[string]func(prefix string) ([]completionItem, string)
}

var (
	topLevelCommands = []completionItem{
		{Value: "doctor", Desc: "Check that Docker or Podman with Compose is available"},
		{Value: "init", Desc: "Initialize the workspace after accepting the Minecraft EULA"},
		{Value: "catalog", Desc: "List or sync official and local profiles"},
		{Value: "profile", Desc: "Create, validate, or inspect custom .env profiles"},
		{Value: "create", Desc: "Create a server from official:ID or local:ID"},
		{Value: "start", Desc: "Start a server and show its connection address"},
		{Value: "stop", Desc: "Stop a running server"},
		{Value: "restart", Desc: "Restart a server"},
		{Value: "status", Desc: "Show server status"},
		{Value: "logs", Desc: "Follow server logs"},
		{Value: "backup", Desc: "Back up one, several, or all servers (or list backups)"},
		{Value: "restore", Desc: "Restore one, several, or all servers from backups"},
		{Value: "tui", Desc: "Launch the interactive terminal UI"},
		{Value: "serve", Desc: "Start the management HTTP API for the web panel"},
		{Value: "panel", Desc: "Deploy or manage the self-hosted web panel in Docker"},
		{Value: "upgrade", Desc: "Download and verify the latest mcservers binary"},
		{Value: "uninstall", Desc: "Remove mcservers binary and shell autocomplete"},
		{Value: "completion", Desc: "Generate or manage shell autocomplete"},
		{Value: "version", Desc: "Print the CLI version"},
		{Value: "help", Desc: "Show CLI usage help"},
	}

	globalFlags = []completionItem{
		{Value: "--dir", Desc: "Workspace directory (default ~/minecraft-servers)"},
		{Value: "--runtime", Desc: "Container runtime: auto, docker, or podman"},
		{Value: "--help", Desc: "Show help"},
	}

	completionShells = []completionItem{
		{Value: "bash", Desc: "Print bash completion script"},
		{Value: "zsh", Desc: "Print zsh completion script"},
		{Value: "fish", Desc: "Print fish completion script"},
		{Value: "powershell", Desc: "Print PowerShell completion script"},
		{Value: "install", Desc: "Install and verify shell autocomplete"},
		{Value: "status", Desc: "Verify whether shell autocomplete is active"},
		{Value: "uninstall", Desc: "Remove installed shell autocomplete"},
	}
)

func runCompletion(args []string, out, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: mcservers completion <bash|zsh|fish|powershell|install|status|uninstall>")
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	switch sub {
	case "install", "status", "uninstall":
		return runCompletionAction(sub, args[1:], out, stderr)
	case "bash", "zsh", "fish", "powershell":
		if len(args) != 1 {
			return fmt.Errorf("usage: mcservers completion %s", sub)
		}
		switch sub {
		case "bash":
			_, err := io.WriteString(out, bashCompletionScript)
			return err
		case "zsh":
			_, err := io.WriteString(out, zshCompletionScript)
			return err
		case "fish":
			_, err := io.WriteString(out, fishCompletionScript)
			return err
		default:
			_, err := io.WriteString(out, powershellCompletionScript)
			return err
		}
	default:
		return fmt.Errorf("unsupported shell or action %q (use bash, zsh, fish, powershell, install, status, or uninstall)", args[0])
	}
}

func runHiddenComplete(args []string, out io.Writer) error {
	items, directive := computeCompletions(args, defaultWorkspaceDir(), listLocalInterfaces)
	for _, item := range items {
		if item.Desc != "" {
			fmt.Fprintf(out, "%s\t%s\n", item.Value, item.Desc)
		} else {
			fmt.Fprintln(out, item.Value)
		}
	}
	fmt.Fprintln(out, directive)
	return nil
}

func defaultWorkspaceDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "minecraft-servers")
}

func listLocalInterfaces() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(ifaces))
	for _, iface := range ifaces {
		if iface.Name != "" {
			names = append(names, iface.Name)
		}
	}
	slices.Sort(names)
	return names
}

func computeCompletions(
	words []string,
	defaultDir string,
	ifaceNamesFn func() []string,
) ([]completionItem, string) {
	if len(words) == 0 {
		return filterItems(topLevelCommands, ""), completeDirectiveDefault
	}

	current := words[len(words)-1]
	prevWords := words[:len(words)-1]

	// Parse leading global flags (--dir, --runtime) before the command.
	workspaceDir := defaultDir
	i := 0
	for i < len(prevWords) {
		tok := prevWords[i]
		if !strings.HasPrefix(tok, "-") {
			break
		}
		if tok == "--dir" || tok == "-dir" {
			if i+1 < len(prevWords) {
				workspaceDir = prevWords[i+1]
				i += 2
				continue
			}
			// Completing the value of --dir.
			return nil, completeDirectiveDirs
		}
		if strings.HasPrefix(tok, "--dir=") || strings.HasPrefix(tok, "-dir=") {
			_, val, _ := strings.Cut(tok, "=")
			workspaceDir = val
			i++
			continue
		}
		if tok == "--runtime" || tok == "-runtime" {
			if i+1 < len(prevWords) {
				i += 2
				continue
			}
			return filterItems(runtimeChoices(), current), completeDirectiveDefault
		}
		if strings.HasPrefix(tok, "--runtime=") || strings.HasPrefix(tok, "-runtime=") {
			i++
			continue
		}
		i++
	}

	// No command yet: completing either global flag/value or a top-level command.
	if i >= len(prevWords) {
		if flagName, valPrefix, hasEq := splitFlagEquals(current); hasEq {
			switch flagName {
			case "--dir", "-dir":
				return nil, completeDirectiveDirs
			case "--runtime", "-runtime":
				return prefixFlagEquals(flagName, filterItems(runtimeChoices(), valPrefix)), completeDirectiveDefault
			}
		}
		if strings.HasPrefix(current, "-") {
			return filterItems(globalFlags, current), completeDirectiveDefault
		}
		return filterItems(topLevelCommands, current), completeDirectiveDefault
	}

	command := prevWords[i]
	cmdPrev := prevWords[i+1:]

	switch command {
	case "init":
		return completeWithSpec(cmdPrev, current, completionSpec{
			Flags: []completionItem{
				{Value: "--accept-eula", Desc: "Accept the Minecraft EULA"},
				{Value: "--help", Desc: "Show help"},
			},
		}, nil)

	case "catalog":
		if len(cmdPrev) == 0 {
			return filterItems([]completionItem{
				{Value: "list", Desc: "List official and local profiles"},
				{Value: "sync", Desc: "Download and verify the latest official catalog"},
			}, current), completeDirectiveDefault
		}
		return nil, completeDirectiveDefault

	case "profile":
		return completeProfile(workspaceDir, cmdPrev, current)

	case "create":
		if strings.HasPrefix(current, "-") {
			return filterItems([]completionItem{{Value: "--help", Desc: "Show help"}}, current), completeDirectiveDefault
		}
		if len(cmdPrev) == 0 {
			return filterItems(officialProfileIDItems(workspaceDir), current), completeDirectiveDefault
		}
		if len(cmdPrev) == 1 {
			return filterItems(catalogProfileItems(workspaceDir), current), completeDirectiveDefault
		}
		return nil, completeDirectiveDefault

	case "start":
		if strings.HasPrefix(current, "-") {
			return filterItems([]completionItem{{Value: "--help", Desc: "Show help"}}, current), completeDirectiveDefault
		}
		if len(cmdPrev) == 0 {
			items := append(workspaceServerItems(workspaceDir), catalogProfileItems(workspaceDir)...)
			return filterItems(items, current), completeDirectiveDefault
		}
		return nil, completeDirectiveDefault

	case "stop", "restart", "status", "logs":
		if strings.HasPrefix(current, "-") {
			return filterItems([]completionItem{{Value: "--help", Desc: "Show help"}}, current), completeDirectiveDefault
		}
		if len(cmdPrev) == 0 {
			return filterItems(workspaceServerItems(workspaceDir), current), completeDirectiveDefault
		}
		return nil, completeDirectiveDefault

	case "backup":
		return completeBackup(workspaceDir, cmdPrev, current)

	case "restore":
		return completeRestore(workspaceDir, cmdPrev, current)

	case "tui":
		return completeWithSpec(cmdPrev, current, completionSpec{
			Flags: []completionItem{
				{Value: "--dump", Desc: "Print server state as table|json and exit"},
				{Value: "--help", Desc: "Show help"},
			},
			FlagValue: map[string]func(string) ([]completionItem, string){
				"--dump": staticChoices(
					completionItem{Value: "table", Desc: "Print server state as an aligned table"},
					completionItem{Value: "json", Desc: "Print server state as JSON"},
				),
			},
		}, nil)

	case "serve":
		if len(cmdPrev) == 0 && !strings.HasPrefix(current, "-") {
			return filterItems([]completionItem{
				{Value: "start", Desc: "Start background management API using saved workspace settings"},
				{Value: "restart", Desc: "Restart background management API using saved workspace settings"},
				{Value: "status", Desc: "Show background management API status"},
				{Value: "stop", Desc: "Stop background management API"},
			}, current), completeDirectiveDefault
		}
		servePrev := cmdPrev
		if len(servePrev) > 0 && (servePrev[0] == "start" || servePrev[0] == "restart") {
			servePrev = servePrev[1:]
		}
		return completeWithSpec(servePrev, current, completionSpec{
			Flags: []completionItem{
				{Value: "--daemon", Desc: "Run the management API in the background"},
				{Value: "--listen", Desc: "Address to listen on (HOST:PORT)"},
				{Value: "--bind", Desc: "Interface name, IP address, or global"},
				{Value: "--port", Desc: "TCP port to listen on"},
				{Value: "--global", Desc: "Listen on all network interfaces (0.0.0.0)"},
				{Value: "--token", Desc: "Bearer API token"},
				{Value: "--cors-origin", Desc: "Comma-separated allowed CORS origins"},
				{Value: "--tunnel", Desc: "Optional HTTPS tunnel provider: none, cloudflare, cloudflare-named, or tailscale"},
				{Value: "--tunnel-token", Desc: "Cloudflare Named Tunnel token"},
				{Value: "--help", Desc: "Show help"},
			},
			FlagValue: map[string]func(string) ([]completionItem, string){
				"--tunnel": staticChoices(
					completionItem{Value: "none", Desc: "Disable HTTPS tunnel"},
					completionItem{Value: "cloudflare", Desc: "Expose API via Cloudflare Quick Tunnel"},
					completionItem{Value: "cloudflare-named", Desc: "Expose API via Cloudflare Named Tunnel"},
					completionItem{Value: "tailscale", Desc: "Expose API via Tailscale Serve"},
				),
				"--bind": func(prefix string) ([]completionItem, string) {
					items := []completionItem{
						{Value: "localhost", Desc: "Bind to 127.0.0.1"},
						{Value: "global", Desc: "Bind to 0.0.0.0 (all interfaces)"},
					}
					if ifaceNamesFn != nil {
						for _, name := range ifaceNamesFn() {
							items = append(items, completionItem{Value: name, Desc: "Network interface"})
						}
					}
					return filterItems(items, prefix), completeDirectiveDefault
				},
				"--listen": staticChoices(
					completionItem{Value: "127.0.0.1:8080", Desc: "Loopback default"},
					completionItem{Value: "0.0.0.0:8080", Desc: "All interfaces"},
				),
				"--port": staticChoices(
					completionItem{Value: "8080", Desc: "Default API port"},
					completionItem{Value: "8443", Desc: "Alternate port"},
				),
			},
		}, nil)

	case "panel":
		return completePanel(cmdPrev, current)

	case "upgrade":
		return completeWithSpec(cmdPrev, current, completionSpec{
			Flags: []completionItem{
				{Value: "--force", Desc: "Re-download and replace even if up to date"},
				{Value: "--version", Desc: "Install a specific release tag"},
				{Value: "--no-completion", Desc: "Skip automatic shell autocomplete verification"},
				{Value: "--help", Desc: "Show help"},
			},
		}, nil)

	case "uninstall":
		return completeWithSpec(cmdPrev, current, completionSpec{
			Flags: []completionItem{
				{Value: "--purge-workspace", Desc: "Also delete the workspace directory (requires --yes)"},
				{Value: "--yes", Desc: "Confirm destructive workspace deletion"},
				{Value: "--help", Desc: "Show help"},
			},
		}, nil)

	case "completion":
		if len(cmdPrev) == 0 {
			return filterItems(completionShells, current), completeDirectiveDefault
		}
		if cmdPrev[0] == "install" || cmdPrev[0] == "status" || cmdPrev[0] == "uninstall" {
			return completeWithSpec(cmdPrev[1:], current, completionSpec{
				Flags: []completionItem{
					{Value: "--shell", Desc: "Target shell (zsh, bash, or fish)"},
					{Value: "--help", Desc: "Show help"},
				},
				FlagValue: map[string]func(string) ([]completionItem, string){
					"--shell": staticChoices(
						completionItem{Value: "zsh", Desc: "Zsh shell"},
						completionItem{Value: "bash", Desc: "Bash shell"},
						completionItem{Value: "fish", Desc: "Fish shell"},
					),
				},
			}, nil)
		}
		return nil, completeDirectiveDefault

	case "doctor", "version", "help":
		if strings.HasPrefix(current, "-") {
			return filterItems([]completionItem{{Value: "--help", Desc: "Show help"}}, current), completeDirectiveDefault
		}
		return nil, completeDirectiveDefault
	}

	return nil, completeDirectiveDefault
}

func completeProfile(workspaceDir string, prev []string, current string) ([]completionItem, string) {
	if len(prev) == 0 {
		return filterItems([]completionItem{
			{Value: "init", Desc: "Create a custom local .env profile"},
			{Value: "validate", Desc: "Validate a .env file or catalog profile"},
			{Value: "show", Desc: "Print the .env contents of a profile"},
			{Value: "help", Desc: "Show profile help"},
		}, current), completeDirectiveDefault
	}

	sub, rest := prev[0], prev[1:]
	switch sub {
	case "init":
		return completeWithSpec(rest, current, completionSpec{
			Flags: []completionItem{
				{Value: "--from", Desc: "Clone an official:ID or local:ID profile"},
				{Value: "--type", Desc: "Server type (VANILLA, PAPER, FABRIC, ...)"},
				{Value: "--version", Desc: "Minecraft version (e.g. 1.21.4 or LATEST)"},
				{Value: "--memory", Desc: "JVM heap memory (e.g. 4G, 8G)"},
				{Value: "--java", Desc: "Java image tag (e.g. java21, java17)"},
				{Value: "--modpack", Desc: "CurseForge URL/slug or Modrinth slug"},
				{Value: "--max-players", Desc: "Maximum player count (1-1000)"},
				{Value: "--difficulty", Desc: "Difficulty: peaceful, easy, normal, hard"},
				{Value: "--motd", Desc: "Server MOTD"},
				{Value: "--extra", Desc: "Extra KEY=VALUE setting (repeatable)"},
				{Value: "--output", Desc: "Custom output path or '-' for stdout"},
				{Value: "--force", Desc: "Overwrite an existing local profile"},
				{Value: "--interactive", Desc: "Prompt interactively for settings"},
				{Value: "--help", Desc: "Show help"},
			},
			FlagValue: map[string]func(string) ([]completionItem, string){
				"--from": func(prefix string) ([]completionItem, string) {
					return filterItems(catalogProfileItems(workspaceDir), prefix), completeDirectiveDefault
				},
				"--type": staticChoices(
					completionItem{Value: "VANILLA", Desc: "Vanilla Minecraft"},
					completionItem{Value: "PAPER", Desc: "Paper (high-performance plugins)"},
					completionItem{Value: "FABRIC", Desc: "Fabric mod loader"},
					completionItem{Value: "FORGE", Desc: "Forge mod loader"},
					completionItem{Value: "NEOFORGE", Desc: "NeoForge mod loader"},
					completionItem{Value: "AUTO_CURSEFORGE", Desc: "CurseForge modpack"},
					completionItem{Value: "MODRINTH", Desc: "Modrinth modpack"},
				),
				"--version": staticChoices(
					completionItem{Value: "LATEST", Desc: "Latest stable release"},
					completionItem{Value: "1.21.4", Desc: "Minecraft 1.21.4"},
					completionItem{Value: "1.21.1", Desc: "Minecraft 1.21.1"},
					completionItem{Value: "1.20.4", Desc: "Minecraft 1.20.4"},
					completionItem{Value: "1.20.1", Desc: "Minecraft 1.20.1"},
				),
				"--memory": staticChoices(
					completionItem{Value: "2G", Desc: "2 GiB RAM"},
					completionItem{Value: "4G", Desc: "4 GiB RAM"},
					completionItem{Value: "6G", Desc: "6 GiB RAM"},
					completionItem{Value: "8G", Desc: "8 GiB RAM"},
					completionItem{Value: "12G", Desc: "12 GiB RAM"},
					completionItem{Value: "16G", Desc: "16 GiB RAM"},
				),
				"--java": staticChoices(
					completionItem{Value: "java21", Desc: "Java 21 (MC 1.20.5+)"},
					completionItem{Value: "java17", Desc: "Java 17 (MC 1.18–1.20.4)"},
					completionItem{Value: "java25", Desc: "Java 25"},
					completionItem{Value: "java8", Desc: "Java 8 (legacy 1.12.2)"},
				),
				"--difficulty": staticChoices(
					completionItem{Value: "peaceful", Desc: "Peaceful"},
					completionItem{Value: "easy", Desc: "Easy"},
					completionItem{Value: "normal", Desc: "Normal"},
					completionItem{Value: "hard", Desc: "Hard"},
				),
				"--output": func(_ string) ([]completionItem, string) {
					return nil, completeDirectiveFiles
				},
			},
		}, nil)

	case "validate":
		if len(rest) == 0 {
			return filterItems(catalogProfileItems(workspaceDir), current), completeDirectiveFiles
		}
		return nil, completeDirectiveDefault

	case "show":
		if len(rest) == 0 {
			return filterItems(catalogProfileItems(workspaceDir), current), completeDirectiveDefault
		}
		return nil, completeDirectiveDefault
	}

	return nil, completeDirectiveDefault
}

func completePanel(prev []string, current string) ([]completionItem, string) {
	if len(prev) == 0 {
		return filterItems([]completionItem{
			{Value: "start", Desc: "Start the self-hosted web panel container"},
			{Value: "stop", Desc: "Stop the web panel container"},
			{Value: "restart", Desc: "Recreate the web panel container"},
			{Value: "status", Desc: "Show web panel container status"},
			{Value: "logs", Desc: "Follow web panel container logs"},
		}, current), completeDirectiveDefault
	}
	sub, rest := prev[0], prev[1:]
	if sub == "start" || sub == "restart" {
		return completeWithSpec(rest, current, completionSpec{
			Flags: []completionItem{
				{Value: "--port", Desc: "Host port to publish the web panel on"},
				{Value: "--bind", Desc: "Host IP to bind the web panel to"},
				{Value: "--image", Desc: "Panel container image"},
				{Value: "--user", Desc: "Admin username"},
				{Value: "--password", Desc: "Admin password"},
				{Value: "--public-view", Desc: "Allow unauthenticated public dashboard"},
				{Value: "--help", Desc: "Show help"},
			},
			FlagValue: map[string]func(string) ([]completionItem, string){
				"--public-view": staticChoices(
					completionItem{Value: "true", Desc: "Enable public dashboard"},
					completionItem{Value: "false", Desc: "Require login for dashboard"},
				),
				"--bind": staticChoices(
					completionItem{Value: "127.0.0.1", Desc: "Loopback only"},
					completionItem{Value: "0.0.0.0", Desc: "All interfaces"},
				),
				"--port": staticChoices(
					completionItem{Value: "3777", Desc: "Default web panel port"},
				),
			},
		}, nil)
	}
	return nil, completeDirectiveDefault
}

func completeWithSpec(
	prev []string,
	current string,
	spec completionSpec,
	positional func(pos int, prefix string) ([]completionItem, string),
) ([]completionItem, string) {
	if len(prev) > 0 {
		last := normalizeFlagName(prev[len(prev)-1])
		if fn, ok := spec.FlagValue[last]; ok {
			return fn(current)
		}
	}
	if flagName, valPrefix, hasEq := splitFlagEquals(current); hasEq {
		if fn, ok := spec.FlagValue[normalizeFlagName(flagName)]; ok {
			items, dir := fn(valPrefix)
			return prefixFlagEquals(flagName, items), dir
		}
		return nil, completeDirectiveDefault
	}
	if strings.HasPrefix(current, "-") || positional == nil {
		return filterItems(spec.Flags, current), completeDirectiveDefault
	}
	return positional(0, current)
}

func runtimeChoices() []completionItem {
	return []completionItem{
		{Value: "auto", Desc: "Auto-detect Docker or Podman"},
		{Value: "docker", Desc: "Use Docker"},
		{Value: "podman", Desc: "Use Podman"},
	}
}

func staticChoices(items ...completionItem) func(string) ([]completionItem, string) {
	return func(prefix string) ([]completionItem, string) {
		return filterItems(items, prefix), completeDirectiveDefault
	}
}

func completeBackup(workspaceDir string, prev []string, current string) ([]completionItem, string) {
	if len(prev) > 0 && (prev[0] == "list" || prev[0] == "ls") {
		if strings.HasPrefix(current, "-") {
			return filterItems([]completionItem{
				{Value: "--all", Desc: "List backups for all servers"},
				{Value: "--help", Desc: "Show help"},
			}, current), completeDirectiveDefault
		}
		return filterItems(workspaceServerItems(workspaceDir), current), completeDirectiveDefault
	}
	if strings.HasPrefix(current, "-") {
		return filterItems([]completionItem{
			{Value: "--all", Desc: "Back up all configured servers"},
			{Value: "--stop", Desc: "Stop running servers before backup and restart afterwards"},
			{Value: "--yes", Desc: "Skip confirmation prompt"},
			{Value: "--help", Desc: "Show help"},
		}, current), completeDirectiveDefault
	}
	var items []completionItem
	if len(prev) == 0 {
		items = append(items, completionItem{Value: "list", Desc: "List existing backups"})
	}
	items = append(items, workspaceServerItems(workspaceDir)...)
	return filterItems(items, current), completeDirectiveDefault
}

func completeRestore(workspaceDir string, prev []string, current string) ([]completionItem, string) {
	if strings.HasPrefix(current, "-") {
		return filterItems([]completionItem{
			{Value: "--all", Desc: "Restore all servers with backups (latest)"},
			{Value: "--latest", Desc: "Restore the latest backup for each target server"},
			{Value: "--stop", Desc: "Stop running servers before restore and restart afterwards"},
			{Value: "--yes", Desc: "Skip confirmation prompt"},
			{Value: "--help", Desc: "Show help"},
		}, current), completeDirectiveDefault
	}
	hasLatestOrAll := false
	var positional []string
	for _, tok := range prev {
		if tok == "--latest" || tok == "-latest" || tok == "--all" || tok == "-all" {
			hasLatestOrAll = true
			continue
		}
		if strings.HasPrefix(tok, "-") {
			continue
		}
		positional = append(positional, tok)
	}
	if !hasLatestOrAll && len(positional) == 1 {
		return filterItems(workspaceBackupItems(workspaceDir, positional[0]), current), completeDirectiveDefault
	}
	return filterItems(workspaceServerItems(workspaceDir), current), completeDirectiveDefault
}

func workspaceBackupItems(workspaceDir, server string) []completionItem {
	if workspaceDir == "" || server == "" {
		return nil
	}
	ws, err := standalone.Open(workspaceDir)
	if err != nil {
		return nil
	}
	list, err := ws.ListBackups(server)
	if err != nil {
		return nil
	}
	items := make([]completionItem, 0, len(list))
	for _, b := range list {
		items = append(items, completionItem{
			Value: b.File,
			Desc:  fmt.Sprintf("%s (%s)", standalone.FormatBytes(b.SizeBytes), b.Modified.UTC().Format("2006-01-02 15:04")),
		})
	}
	return items
}

func workspaceServerItems(workspaceDir string) []completionItem {
	if workspaceDir == "" {
		return nil
	}
	ws, err := standalone.Open(workspaceDir)
	if err != nil {
		return nil
	}
	instances, err := ws.ListInstances()
	if err != nil {
		return nil
	}
	items := make([]completionItem, 0, len(instances))
	for _, inst := range instances {
		desc := strings.TrimSpace(inst.Type + " " + inst.Version)
		if inst.Memory != "" {
			if desc != "" {
				desc += " (" + inst.Memory + ")"
			} else {
				desc = inst.Memory
			}
		}
		items = append(items, completionItem{Value: inst.Name, Desc: desc})
	}
	return items
}

func catalogProfileItems(workspaceDir string) []completionItem {
	cat, err := catalog.Open(workspaceDir, version)
	if err != nil {
		return nil
	}
	profiles := cat.List()
	items := make([]completionItem, 0, len(profiles))
	for _, p := range profiles {
		items = append(items, completionItem{
			Value: p.Source + ":" + p.ID,
			Desc:  p.Source + " profile",
		})
	}
	return items
}

func officialProfileIDItems(workspaceDir string) []completionItem {
	cat, err := catalog.Open(workspaceDir, version)
	if err != nil {
		return nil
	}
	profiles := cat.List()
	items := make([]completionItem, 0, len(profiles))
	for _, p := range profiles {
		if p.Source != "official" {
			continue
		}
		items = append(items, completionItem{
			Value: p.ID,
			Desc:  "Official server name",
		})
	}
	return items
}

func filterItems(items []completionItem, prefix string) []completionItem {
	if prefix == "" {
		return items
	}
	out := make([]completionItem, 0, len(items))
	for _, item := range items {
		if strings.HasPrefix(item.Value, prefix) {
			out = append(out, item)
		}
	}
	return out
}

func splitFlagEquals(tok string) (flagName, value string, ok bool) {
	if !strings.HasPrefix(tok, "-") {
		return "", "", false
	}
	flagName, value, ok = strings.Cut(tok, "=")
	return flagName, value, ok
}

func normalizeFlagName(flagName string) string {
	if strings.HasPrefix(flagName, "-") && !strings.HasPrefix(flagName, "--") {
		return "-" + flagName
	}
	return flagName
}

func prefixFlagEquals(flagName string, items []completionItem) []completionItem {
	out := make([]completionItem, len(items))
	for i, item := range items {
		out[i] = completionItem{
			Value: flagName + "=" + item.Value,
			Desc:  item.Desc,
		}
	}
	return out
}

const bashCompletionScript = `# bash completion for mcservers
# Load with: source <(mcservers completion bash)

_mcservers_completions() {
  local cur words out line directive
  cur="${COMP_WORDS[COMP_CWORD]}"
  words=("${COMP_WORDS[@]:1:COMP_CWORD}")

  out="$(mcservers __complete "${words[@]}" 2>/dev/null)" || return
  directive="$(printf '%s\n' "$out" | tail -n 1)"

  local candidates=()
  while IFS= read -r line; do
    [[ "$line" == :* ]] && continue
    [[ -z "$line" ]] && continue
    candidates+=("${line%%$'\t'*}")
  done <<< "$out"

  COMPREPLY=()
  if (( ${#candidates[@]} > 0 )); then
    mapfile -t COMPREPLY < <(compgen -W "$(printf '%s\n' "${candidates[@]}")" -- "$cur")
  fi

  case "$directive" in
    :dirs)
      mapfile -t -O "${#COMPREPLY[@]}" COMPREPLY < <(compgen -d -- "$cur")
      ;;
    :files)
      mapfile -t -O "${#COMPREPLY[@]}" COMPREPLY < <(compgen -f -- "$cur")
      ;;
  esac
}

complete -F _mcservers_completions mcservers
`

const zshCompletionScript = `#compdef mcservers
# zsh completion for mcservers
# Load with: source <(mcservers completion zsh)

_mcservers() {
  local -a args lines completions
  local directive line val desc

  args=("${words[@]:1:$((CURRENT - 1))}")
  lines=("${(@f)$(mcservers __complete "${args[@]}" 2>/dev/null)}")
  (( ${#lines[@]} == 0 )) && return

  directive="${lines[-1]}"
  completions=()
  for line in "${lines[@]:0:-1}"; do
    [[ -z "$line" ]] && continue
    if [[ "$line" == *$'\t'* ]]; then
      val="${line%%$'\t'*}"
      desc="${line#*$'\t'}"
      completions+=("${val//:/\\:}:${desc}")
    else
      completions+=("${line//:/\\:}")
    fi
  done

  if (( ${#completions[@]} > 0 )); then
    _describe 'mcservers' completions
  fi

  case "$directive" in
    :dirs)
      _path_files -/
      ;;
    :files)
      _files
      ;;
  esac
}

if [[ "${zsh_eval_context[-1]}" == "loadautofunc" ]]; then
  _mcservers "$@"
elif (( $+functions[compdef] )); then
  compdef _mcservers mcservers
else
  autoload -Uz compinit && compinit -C && compdef _mcservers mcservers
fi
`

const fishCompletionScript = `# fish completion for mcservers
# Load with: mcservers completion fish | source

function __mcservers_complete
  set -l tokens (commandline -opc)
  set -e tokens[1]
  set -l cur (commandline -ct)
  set -l out (mcservers __complete $tokens "$cur" 2>/dev/null)
  set -l count (count $out)
  if test $count -lt 1
    return
  end
  set -l directive $out[$count]
  if test $count -gt 1
    for line in $out[1..(math $count - 1)]
      if test -n "$line"
        printf '%s\n' "$line"
      end
    end
  end
  if test "$directive" = ":dirs"
    __fish_complete_directories "$cur"
  else if test "$directive" = ":files"
    __fish_complete_path "$cur"
  end
end

complete -c mcservers -f -a '(__mcservers_complete)'
`

const powershellCompletionScript = `# PowerShell completion for mcservers
# Load with: mcservers completion powershell | Out-String | Invoke-Expression

Register-ArgumentCompleter -Native -CommandName 'mcservers' -ScriptBlock {
  param($wordToComplete, $commandAst, $cursorPosition)

  $tokens = @()
  $elements = $commandAst.CommandElements
  for ($i = 1; $i -lt $elements.Count; $i++) {
    $tokens += $elements[$i].Extent.Text
  }
  if ($wordToComplete -eq '' -or ($tokens.Count -gt 0 -and $tokens[-1] -ne $wordToComplete)) {
    $tokens += $wordToComplete
  }

  $lines = & mcservers __complete @tokens 2>$null
  if (-not $lines) { return }

  foreach ($line in $lines) {
    if ($line.StartsWith(':')) { continue }
    if ([string]::IsNullOrWhiteSpace($line)) { continue }
    $parts = $line -split "\t", 2
    $val = $parts[0]
    $tip = if ($parts.Count -gt 1 -and $parts[1]) { $parts[1] } else { $val }
    [System.Management.Automation.CompletionResult]::new($val, $val, 'ParameterValue', $tip)
  }
}
`
