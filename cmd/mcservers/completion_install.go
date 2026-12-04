package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	completionMarkerStart = "# >>> mcservers completion >>>"
	completionMarkerEnd   = "# <<< mcservers completion <<<"
)

type shellEnv struct {
	Home    string
	Shell   string
	Zdotdir string
}

type completionInstallResult struct {
	Shell      string
	ScriptPath string
	RCPath     string
	Verified   bool
}

func currentShellEnv() (shellEnv, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return shellEnv{}, fmt.Errorf("resolve home directory: %w", err)
	}
	return shellEnv{
		Home:    home,
		Shell:   os.Getenv("SHELL"),
		Zdotdir: os.Getenv("ZDOTDIR"),
	}, nil
}

func detectShellName(explicit, shellPath string) (string, error) {
	raw := strings.TrimSpace(explicit)
	if raw == "" {
		raw = filepath.Base(strings.TrimSpace(shellPath))
	}
	switch strings.ToLower(raw) {
	case "zsh":
		return "zsh", nil
	case "bash":
		return "bash", nil
	case "fish":
		return "fish", nil
	case "":
		return "", errors.New("could not detect shell from $SHELL (pass --shell zsh|bash|fish)")
	default:
		return "", fmt.Errorf("unsupported shell %q for automatic installation (supported: zsh, bash, fish)", raw)
	}
}

func completionScriptPath(env shellEnv, shell string) string {
	switch shell {
	case "fish":
		return filepath.Join(env.Home, ".config", "fish", "completions", "mcservers.fish")
	case "zsh":
		return filepath.Join(env.Home, ".local", "share", "mcservers", "completions", "mcservers.zsh")
	case "bash":
		return filepath.Join(env.Home, ".local", "share", "mcservers", "completions", "mcservers.bash")
	default:
		return ""
	}
}

func completionRCPath(env shellEnv, shell string) string {
	switch shell {
	case "zsh":
		base := strings.TrimSpace(env.Zdotdir)
		if base == "" {
			base = env.Home
		}
		return filepath.Join(base, ".zshrc")
	case "bash":
		bashrc := filepath.Join(env.Home, ".bashrc")
		if _, err := os.Stat(bashrc); err == nil {
			return bashrc
		}
		bashProfile := filepath.Join(env.Home, ".bash_profile")
		if _, err := os.Stat(bashProfile); err == nil {
			return bashProfile
		}
		return bashrc
	default:
		return ""
	}
}

func completionRCBlock(shell, scriptPath string) string {
	quoted := singleQuotePOSIX(scriptPath)
	switch shell {
	case "zsh":
		return fmt.Sprintf("%s\n[ -f %s ] && source %s\n%s", completionMarkerStart, quoted, quoted, completionMarkerEnd)
	case "bash":
		return fmt.Sprintf("%s\n[ -f %s ] && . %s\n%s", completionMarkerStart, quoted, quoted, completionMarkerEnd)
	default:
		return ""
	}
}

func singleQuotePOSIX(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func completionScriptBody(shell string) (string, error) {
	switch shell {
	case "zsh":
		return zshCompletionScript, nil
	case "bash":
		return bashCompletionScript, nil
	case "fish":
		return fishCompletionScript, nil
	default:
		return "", fmt.Errorf("unsupported shell %q", shell)
	}
}

func writeFileAtomicNoSymlink(path string, content []byte, perm os.FileMode) error {
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to write completion script through symlink %s", path)
		}
		if info.IsDir() {
			return fmt.Errorf("completion target %s is a directory", path)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create completion directory %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".mcservers-comp-*")
	if err != nil {
		return fmt.Errorf("create temp completion file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func upsertManagedBlock(existing, block string) (string, error) {
	startIdx := strings.Index(existing, completionMarkerStart)
	endIdx := strings.Index(existing, completionMarkerEnd)

	if startIdx != -1 || endIdx != -1 {
		if startIdx == -1 || endIdx == -1 || endIdx < startIdx {
			return "", errors.New("found malformed mcservers completion markers in shell rc file; remove them manually and retry")
		}
		endPos := endIdx + len(completionMarkerEnd)
		updated := existing[:startIdx] + block + existing[endPos:]
		if !strings.HasSuffix(updated, "\n") {
			updated += "\n"
		}
		return updated, nil
	}

	if existing == "" {
		return block + "\n", nil
	}
	sep := "\n"
	if !strings.HasSuffix(existing, "\n") {
		sep = "\n\n"
	}
	return existing + sep + block + "\n", nil
}

func removeManagedBlock(existing string) (string, bool, error) {
	startIdx := strings.Index(existing, completionMarkerStart)
	endIdx := strings.Index(existing, completionMarkerEnd)
	if startIdx == -1 && endIdx == -1 {
		return existing, false, nil
	}
	if startIdx == -1 || endIdx == -1 || endIdx < startIdx {
		return existing, false, errors.New("found malformed mcservers completion markers in shell rc file")
	}

	before := strings.TrimRight(existing[:startIdx], "\n")
	after := strings.TrimLeft(existing[endIdx+len(completionMarkerEnd):], "\n")
	switch {
	case before == "" && after == "":
		return "", true, nil
	case before == "":
		return after, true, nil
	case after == "":
		return before + "\n", true, nil
	default:
		return before + "\n\n" + after, true, nil
	}
}

func resolveEditableRCPath(rcPath string) (string, os.FileMode, error) {
	perm := os.FileMode(0o644)
	info, err := os.Lstat(rcPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return rcPath, perm, nil
		}
		return "", 0, err
	}
	target := rcPath
	if info.Mode()&os.ModeSymlink != 0 {
		resolved, evalErr := filepath.EvalSymlinks(rcPath)
		if evalErr != nil {
			return "", 0, fmt.Errorf("resolve symlink %s: %w", rcPath, evalErr)
		}
		target = resolved
		info, err = os.Stat(target)
		if err != nil {
			return "", 0, err
		}
	}
	if info.IsDir() {
		return "", 0, fmt.Errorf("shell rc path %s is a directory", target)
	}
	return target, info.Mode().Perm(), nil
}

func writeRCFileAtomic(rcPath, content string, perm os.FileMode) error {
	dir := filepath.Dir(rcPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mcservers-rc-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, rcPath)
}

func installShellCompletion(env shellEnv, explicitShell string) (completionInstallResult, error) {
	shell, err := detectShellName(explicitShell, env.Shell)
	if err != nil {
		return completionInstallResult{}, err
	}
	body, err := completionScriptBody(shell)
	if err != nil {
		return completionInstallResult{}, err
	}
	scriptPath := completionScriptPath(env, shell)
	if err := writeFileAtomicNoSymlink(scriptPath, []byte(body), 0o644); err != nil {
		return completionInstallResult{}, err
	}

	rcPath := completionRCPath(env, shell)
	if rcPath != "" {
		targetRC, perm, err := resolveEditableRCPath(rcPath)
		if err != nil {
			return completionInstallResult{}, err
		}
		raw, err := os.ReadFile(targetRC)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return completionInstallResult{}, err
		}
		updated, err := upsertManagedBlock(string(raw), completionRCBlock(shell, scriptPath))
		if err != nil {
			return completionInstallResult{}, err
		}
		if err := writeRCFileAtomic(targetRC, updated, perm); err != nil {
			return completionInstallResult{}, err
		}
	}

	if err := verifyShellCompletion(env, shell); err != nil {
		return completionInstallResult{}, err
	}
	return completionInstallResult{
		Shell:      shell,
		ScriptPath: scriptPath,
		RCPath:     rcPath,
		Verified:   true,
	}, nil
}

func verifyShellCompletion(env shellEnv, shell string) error {
	scriptPath := completionScriptPath(env, shell)
	info, err := os.Lstat(scriptPath)
	if err != nil {
		return fmt.Errorf("completion script missing at %s: %w", scriptPath, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("completion script at %s must not be a symlink", scriptPath)
	}
	raw, err := os.ReadFile(scriptPath)
	if err != nil {
		return fmt.Errorf("read completion script %s: %w", scriptPath, err)
	}
	if !strings.Contains(string(raw), "__complete") {
		return fmt.Errorf("completion script %s does not reference mcservers __complete", scriptPath)
	}

	if rcPath := completionRCPath(env, shell); rcPath != "" {
		rcRaw, err := os.ReadFile(rcPath)
		if err != nil {
			return fmt.Errorf("read shell rc %s: %w", rcPath, err)
		}
		rcText := string(rcRaw)
		if !strings.Contains(rcText, completionMarkerStart) ||
			!strings.Contains(rcText, completionMarkerEnd) ||
			!strings.Contains(rcText, scriptPath) {
			return fmt.Errorf("shell rc %s does not load %s", rcPath, scriptPath)
		}
	}

	// Self-test the live completion engine.
	items, _ := computeCompletions([]string{""}, "", nil)
	if len(items) == 0 {
		return errors.New("completion engine returned no top-level commands")
	}
	return nil
}

func uninstallAllCompletions(env shellEnv) ([]string, error) {
	var removed []string

	scriptPaths := []string{
		completionScriptPath(env, "zsh"),
		completionScriptPath(env, "bash"),
		completionScriptPath(env, "fish"),
	}
	for _, p := range scriptPaths {
		if p == "" {
			continue
		}
		if _, err := os.Lstat(p); err == nil {
			if err := os.Remove(p); err != nil {
				return removed, fmt.Errorf("remove %s: %w", p, err)
			}
			removed = append(removed, p)
		}
	}
	// Clean up empty parent directories created by mcservers.
	compDir := filepath.Join(env.Home, ".local", "share", "mcservers", "completions")
	_ = os.Remove(compDir)
	_ = os.Remove(filepath.Join(env.Home, ".local", "share", "mcservers"))

	rcCandidates := []string{
		filepath.Join(env.Home, ".zshrc"),
		filepath.Join(env.Home, ".bashrc"),
		filepath.Join(env.Home, ".bash_profile"),
	}
	if z := strings.TrimSpace(env.Zdotdir); z != "" && z != env.Home {
		rcCandidates = append(rcCandidates, filepath.Join(z, ".zshrc"))
	}

	seen := make(map[string]struct{}, len(rcCandidates))
	for _, rc := range rcCandidates {
		if _, dup := seen[rc]; dup {
			continue
		}
		seen[rc] = struct{}{}
		target, perm, err := resolveEditableRCPath(rc)
		if err != nil {
			return removed, err
		}
		raw, err := os.ReadFile(target)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return removed, err
		}
		updated, changed, err := removeManagedBlock(string(raw))
		if err != nil {
			return removed, fmt.Errorf("%s: %w", rc, err)
		}
		if !changed {
			continue
		}
		if err := writeRCFileAtomic(target, updated, perm); err != nil {
			return removed, fmt.Errorf("update %s: %w", rc, err)
		}
		removed = append(removed, rc+" (managed block)")
	}
	return removed, nil
}

func ensureShellCompletionAfterUpgrade(out, stderr io.Writer) {
	env, err := currentShellEnv()
	if err != nil {
		fmt.Fprintf(stderr, "warning: could not verify shell autocomplete: %v\n", err)
		return
	}
	res, err := installShellCompletion(env, "")
	if err != nil {
		fmt.Fprintf(stderr, "note: shell autocomplete not auto-configured (%v)\n", err)
		return
	}
	fmt.Fprintf(out, "Shell autocomplete (%s) verified and active.\n", res.Shell)
}

func runCompletionAction(action string, args []string, out, stderr io.Writer) error {
	env, err := currentShellEnv()
	if err != nil {
		return err
	}
	return runCompletionActionWithEnv(action, args, env, out, stderr)
}

func runCompletionActionWithEnv(action string, args []string, env shellEnv, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("completion "+action, flag.ContinueOnError)
	flags.SetOutput(stderr)
	shellFlag := flags.String("shell", "", "target shell (zsh, bash, or fish; default: detected from $SHELL)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: mcservers completion %s [--shell zsh|bash|fish]", action)
	}

	switch action {
	case "install":
		res, err := installShellCompletion(env, *shellFlag)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Installed and verified %s autocomplete (%s).\n", res.Shell, res.ScriptPath)
		if res.RCPath != "" {
			fmt.Fprintf(out, "Updated %s. Restart your shell or run: source %s\n", res.RCPath, res.RCPath)
		}
		return nil
	case "status":
		shell, err := detectShellName(*shellFlag, env.Shell)
		if err != nil {
			return err
		}
		if err := verifyShellCompletion(env, shell); err != nil {
			return fmt.Errorf("%s autocomplete is not active: %w (run: mcservers completion install --shell %s)", shell, err, shell)
		}
		fmt.Fprintf(out, "Shell autocomplete (%s) is active (%s).\n", shell, completionScriptPath(env, shell))
		return nil
	case "uninstall":
		removed, err := uninstallAllCompletions(env)
		if err != nil {
			return err
		}
		if len(removed) == 0 {
			fmt.Fprintln(out, "No mcservers shell autocomplete configuration found.")
			return nil
		}
		for _, item := range removed {
			fmt.Fprintf(out, "Removed %s\n", item)
		}
		return nil
	default:
		return fmt.Errorf("unknown completion action %q", action)
	}
}

type uninstallConfig struct {
	WorkspaceDir   string
	ExecutablePath string
	Env            shellEnv
}

func runUninstall(dir string, args []string, out, stderr io.Writer) error {
	env, err := currentShellEnv()
	if err != nil {
		return err
	}
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate current executable: %w", err)
	}
	if resolved, evalErr := filepath.EvalSymlinks(execPath); evalErr == nil {
		execPath = resolved
	}
	return runUninstallWithConfig(uninstallConfig{
		WorkspaceDir:   dir,
		ExecutablePath: execPath,
		Env:            env,
	}, args, out, stderr)
}

func runUninstallWithConfig(cfg uninstallConfig, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	flags.SetOutput(stderr)
	purgeWorkspace := flags.Bool("purge-workspace", false, "also delete the workspace directory (servers, worlds, backups); requires --yes")
	yes := flags.Bool("yes", false, "confirm destructive workspace deletion with --purge-workspace")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: mcservers uninstall [--purge-workspace --yes]")
	}
	if *purgeWorkspace && !*yes {
		return errors.New("refusing to delete workspace without --yes (pass --purge-workspace --yes to confirm)")
	}

	removed, err := uninstallAllCompletions(cfg.Env)
	if err != nil {
		return err
	}
	for _, item := range removed {
		fmt.Fprintf(out, "Removed autocomplete: %s\n", item)
	}

	if cfg.ExecutablePath != "" {
		if err := os.Remove(cfg.ExecutablePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove binary %s: %w", cfg.ExecutablePath, err)
		}
		fmt.Fprintf(out, "Removed binary: %s\n", cfg.ExecutablePath)
	}

	if *purgeWorkspace && cfg.WorkspaceDir != "" {
		if err := os.RemoveAll(cfg.WorkspaceDir); err != nil {
			return fmt.Errorf("remove workspace %s: %w", cfg.WorkspaceDir, err)
		}
		fmt.Fprintf(out, "Removed workspace: %s\n", cfg.WorkspaceDir)
	} else if cfg.WorkspaceDir != "" {
		fmt.Fprintf(out, "Preserved workspace at %s (pass --purge-workspace --yes to remove it).\n", cfg.WorkspaceDir)
	}

	fmt.Fprintln(out, "mcservers uninstalled.")
	return nil
}
