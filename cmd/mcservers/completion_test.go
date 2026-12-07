package main

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

func completionValues(items []completionItem) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.Value
	}
	return out
}

func setupCompletionWorkspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	cat, err := catalog.Open(dir, version)
	if err != nil {
		t.Fatalf("open catalog: %v", err)
	}
	vanilla, err := cat.Resolve("official:vanilla")
	if err != nil {
		t.Fatalf("resolve official:vanilla: %v", err)
	}
	for _, name := range []string{"alpha-srv", "beta-srv"} {
		if err := ws.Create(name, vanilla); err != nil {
			t.Fatalf("create server %s: %v", name, err)
		}
	}
	if _, err := catalog.WriteLocalProfile(dir, "custom-pack", vanilla.Env, true); err != nil {
		t.Fatalf("write local profile: %v", err)
	}
	return dir
}

func TestCompletionCommandsAndGlobalFlags(t *testing.T) {
	items, dir := computeCompletions([]string{""}, "", nil)
	if dir != completeDirectiveDefault {
		t.Fatalf("expected %s, got %s", completeDirectiveDefault, dir)
	}
	vals := completionValues(items)
	for _, cmd := range []string{"doctor", "init", "catalog", "profile", "create", "start", "stop", "restart", "status", "logs", "tui", "serve", "panel", "upgrade", "uninstall", "completion", "version"} {
		if !slices.Contains(vals, cmd) {
			t.Fatalf("expected top-level command %q in %v", cmd, vals)
		}
	}

	// Global flags before command.
	flagItems, _ := computeCompletions([]string{"--"}, "", nil)
	flagVals := completionValues(flagItems)
	if !slices.Contains(flagVals, "--dir") || !slices.Contains(flagVals, "--runtime") {
		t.Fatalf("expected --dir and --runtime in %v", flagVals)
	}

	// --runtime values (space and equals forms).
	rtItems, _ := computeCompletions([]string{"--runtime", ""}, "", nil)
	if !slices.Equal(completionValues(rtItems), []string{"auto", "docker", "podman"}) {
		t.Fatalf("unexpected --runtime choices: %v", completionValues(rtItems))
	}
	rtEqItems, _ := computeCompletions([]string{"--runtime=p"}, "", nil)
	if !slices.Equal(completionValues(rtEqItems), []string{"--runtime=podman"}) {
		t.Fatalf("unexpected --runtime= choices: %v", completionValues(rtEqItems))
	}

	// --dir triggers directory directive.
	_, dirDirective := computeCompletions([]string{"--dir", ""}, "", nil)
	if dirDirective != completeDirectiveDirs {
		t.Fatalf("expected %s for --dir, got %s", completeDirectiveDirs, dirDirective)
	}
}

func TestCompletionWorkspaceServersRespectsDir(t *testing.T) {
	wsDir := setupCompletionWorkspace(t)

	for _, cmd := range []string{"stop", "restart", "status", "logs"} {
		items, directive := computeCompletions([]string{"--dir", wsDir, cmd, ""}, "/nonexistent", nil)
		if directive != completeDirectiveDefault {
			t.Fatalf("%s: expected %s, got %s", cmd, completeDirectiveDefault, directive)
		}
		vals := completionValues(items)
		if !slices.Equal(vals, []string{"alpha-srv", "beta-srv"}) {
			t.Fatalf("%s: expected workspace servers, got %v", cmd, vals)
		}

		filtered, _ := computeCompletions([]string{"--dir=" + wsDir, cmd, "al"}, "/nonexistent", nil)
		if !slices.Equal(completionValues(filtered), []string{"alpha-srv"}) {
			t.Fatalf("%s prefix filter: got %v", cmd, completionValues(filtered))
		}
	}

	// start completes both workspace servers and catalog profiles (official:* / local:*).
	startItems, directive := computeCompletions([]string{"--dir", wsDir, "start", ""}, "/nonexistent", nil)
	if directive != completeDirectiveDefault {
		t.Fatalf("start: expected %s, got %s", completeDirectiveDefault, directive)
	}
	startVals := completionValues(startItems)
	for _, want := range []string{"alpha-srv", "beta-srv", "official:vanilla", "local:custom-pack"} {
		if !slices.Contains(startVals, want) {
			t.Fatalf("start: expected %q in completions, got %v", want, startVals)
		}
	}
}

func TestCompletionCatalogAndProfileCommands(t *testing.T) {
	wsDir := setupCompletionWorkspace(t)

	// create arg 1 suggests official IDs; arg 2 suggests official:* and local:* profiles.
	nameItems, _ := computeCompletions([]string{"--dir", wsDir, "create", "van"}, "", nil)
	if !slices.Contains(completionValues(nameItems), "vanilla") {
		t.Fatalf("expected vanilla in create name suggestions, got %v", completionValues(nameItems))
	}
	profileItems, _ := computeCompletions([]string{"--dir", wsDir, "create", "my-srv", ""}, "", nil)
	profileVals := completionValues(profileItems)
	if !slices.Contains(profileVals, "official:vanilla") || !slices.Contains(profileVals, "local:custom-pack") {
		t.Fatalf("expected official:vanilla and local:custom-pack in create profile suggestions, got %v", profileVals)
	}

	// profile validate suggests profiles AND enables file completion.
	valItems, valDir := computeCompletions([]string{"--dir", wsDir, "profile", "validate", "local:"}, "", nil)
	if valDir != completeDirectiveFiles {
		t.Fatalf("expected %s for profile validate, got %s", completeDirectiveFiles, valDir)
	}
	if !slices.Equal(completionValues(valItems), []string{"local:custom-pack"}) {
		t.Fatalf("expected local:custom-pack, got %v", completionValues(valItems))
	}

	// profile init flags & enum values.
	fromItems, _ := computeCompletions([]string{"--dir", wsDir, "profile", "init", "my-pack", "--from", "official:van"}, "", nil)
	if !slices.Contains(completionValues(fromItems), "official:vanilla") {
		t.Fatalf("expected official:vanilla for --from, got %v", completionValues(fromItems))
	}
	typeItems, _ := computeCompletions([]string{"profile", "init", "my-pack", "--type", "P"}, "", nil)
	if !slices.Equal(completionValues(typeItems), []string{"PAPER"}) {
		t.Fatalf("expected PAPER for --type P, got %v", completionValues(typeItems))
	}
	diffItems, _ := computeCompletions([]string{"profile", "init", "--difficulty=h"}, "", nil)
	if !slices.Equal(completionValues(diffItems), []string{"--difficulty=hard"}) {
		t.Fatalf("expected --difficulty=hard, got %v", completionValues(diffItems))
	}
	_, outDir := computeCompletions([]string{"profile", "init", "my-pack", "--output", ""}, "", nil)
	if outDir != completeDirectiveFiles {
		t.Fatalf("expected %s for --output, got %s", completeDirectiveFiles, outDir)
	}
}

func TestCompletionServePanelTuiAndScripts(t *testing.T) {
	// serve subcommands, --tunnel, and --bind (with fake interfaces).
	serveSubs, _ := computeCompletions([]string{"serve", ""}, "", nil)
	if !slices.Equal(completionValues(serveSubs), []string{"start", "restart", "status", "stop"}) {
		t.Fatalf("unexpected serve subcommands: %v", completionValues(serveSubs))
	}
	tunnelItems, _ := computeCompletions([]string{"serve", "--tunnel", ""}, "", nil)
	if !slices.Equal(completionValues(tunnelItems), []string{"none", "cloudflare", "cloudflare-named", "tailscale"}) {
		t.Fatalf("unexpected --tunnel choices: %v", completionValues(tunnelItems))
	}
	bindItems, _ := computeCompletions([]string{"serve", "--bind", ""}, "", func() []string { return []string{"en0", "lo0"} })
	bindVals := completionValues(bindItems)
	if !slices.Contains(bindVals, "localhost") || !slices.Contains(bindVals, "global") || !slices.Contains(bindVals, "en0") {
		t.Fatalf("unexpected --bind choices: %v", bindVals)
	}

	// panel subcommands and flags.
	panelSubs, _ := computeCompletions([]string{"panel", ""}, "", nil)
	if !slices.Equal(completionValues(panelSubs), []string{"start", "stop", "restart", "status", "logs"}) {
		t.Fatalf("unexpected panel subcommands: %v", completionValues(panelSubs))
	}
	pvItems, _ := computeCompletions([]string{"panel", "start", "--public-view", ""}, "", nil)
	if !slices.Equal(completionValues(pvItems), []string{"true", "false"}) {
		t.Fatalf("unexpected --public-view choices: %v", completionValues(pvItems))
	}

	// tui --dump.
	dumpItems, _ := computeCompletions([]string{"tui", "--dump", ""}, "", nil)
	if !slices.Equal(completionValues(dumpItems), []string{"table", "json"}) {
		t.Fatalf("unexpected --dump choices: %v", completionValues(dumpItems))
	}

	// upgrade --no-completion, uninstall flags, and completion install --shell.
	upItems, _ := computeCompletions([]string{"upgrade", "--"}, "", nil)
	if !slices.Contains(completionValues(upItems), "--no-completion") {
		t.Fatalf("expected --no-completion in upgrade flags, got %v", completionValues(upItems))
	}
	unItems, _ := computeCompletions([]string{"uninstall", "--"}, "", nil)
	if !slices.Contains(completionValues(unItems), "--purge-workspace") || !slices.Contains(completionValues(unItems), "--yes") {
		t.Fatalf("expected --purge-workspace and --yes in uninstall flags, got %v", completionValues(unItems))
	}
	compSubs, _ := computeCompletions([]string{"completion", ""}, "", nil)
	if !slices.Contains(completionValues(compSubs), "install") || !slices.Contains(completionValues(compSubs), "status") || !slices.Contains(completionValues(compSubs), "uninstall") {
		t.Fatalf("expected install/status/uninstall in completion subcommands, got %v", completionValues(compSubs))
	}
	compShell, _ := computeCompletions([]string{"completion", "install", "--shell", ""}, "", nil)
	if !slices.Equal(completionValues(compShell), []string{"zsh", "bash", "fish"}) {
		t.Fatalf("unexpected completion install --shell choices: %v", completionValues(compShell))
	}

	// End-to-end CLI invocation of __complete and completion <shell>.
	var out, stderr bytes.Buffer
	if err := runWithInput(context.Background(), []string{"__complete", "catalog", ""}, strings.NewReader(""), &out, &stderr); err != nil {
		t.Fatalf("__complete failed: %v", err)
	}
	if !strings.Contains(out.String(), "list\t") || !strings.Contains(out.String(), "sync\t") {
		t.Fatalf("unexpected __complete output:\n%s", out.String())
	}

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		out.Reset()
		stderr.Reset()
		if err := runWithInput(context.Background(), []string{"completion", shell}, strings.NewReader(""), &out, &stderr); err != nil {
			t.Fatalf("completion %s failed: %v", shell, err)
		}
		if !strings.Contains(out.String(), "__complete") {
			t.Fatalf("expected __complete hook in %s script", shell)
		}
	}

	// Unknown shell rejected.
	out.Reset()
	stderr.Reset()
	if err := runWithInput(context.Background(), []string{"completion", "tcsh"}, strings.NewReader(""), &out, &stderr); err == nil {
		t.Fatal("expected error for unsupported shell tcsh")
	}
}

func TestComputeCompletionsBackupAndRestore(t *testing.T) {
	wsDir := setupCompletionWorkspace(t)
	ws, err := standalone.Open(wsDir)
	if err != nil {
		t.Fatal(err)
	}
	info, err := ws.Backup(context.Background(), "alpha-srv", nil)
	if err != nil {
		t.Fatal(err)
	}

	topItems, _ := computeCompletions([]string{""}, wsDir, nil)
	topVals := completionValues(topItems)
	if !slices.Contains(topVals, "backup") || !slices.Contains(topVals, "restore") {
		t.Fatalf("expected backup and restore in top-level commands, got %v", topVals)
	}

	bakItems, _ := computeCompletions([]string{"--dir", wsDir, "backup", ""}, "/nonexistent", nil)
	bakVals := completionValues(bakItems)
	for _, want := range []string{"list", "alpha-srv", "beta-srv"} {
		if !slices.Contains(bakVals, want) {
			t.Fatalf("backup completions missing %q: %v", want, bakVals)
		}
	}

	bakFlags, _ := computeCompletions([]string{"--dir", wsDir, "backup", "--"}, "/nonexistent", nil)
	bakFlagVals := completionValues(bakFlags)
	for _, want := range []string{"--all", "--stop", "--yes"} {
		if !slices.Contains(bakFlagVals, want) {
			t.Fatalf("backup flag completions missing %q: %v", want, bakFlagVals)
		}
	}

	restFlags, _ := computeCompletions([]string{"--dir", wsDir, "restore", "--"}, "/nonexistent", nil)
	restFlagVals := completionValues(restFlags)
	for _, want := range []string{"--all", "--latest", "--stop", "--yes"} {
		if !slices.Contains(restFlagVals, want) {
			t.Fatalf("restore flag completions missing %q: %v", want, restFlagVals)
		}
	}

	archiveItems, _ := computeCompletions([]string{"--dir", wsDir, "restore", "alpha-srv", ""}, "/nonexistent", nil)
	if !slices.Contains(completionValues(archiveItems), info.File) {
		t.Fatalf("expected backup archive %q in restore completions, got %v", info.File, completionValues(archiveItems))
	}

	latestSrvItems, _ := computeCompletions([]string{"--dir", wsDir, "restore", "--latest", "alpha-srv", ""}, "/nonexistent", nil)
	if !slices.Contains(completionValues(latestSrvItems), "beta-srv") {
		t.Fatalf("expected server names after restore --latest alpha-srv, got %v", completionValues(latestSrvItems))
	}
}
