package standalone

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type serveAutostartSpec struct {
	ServiceID string
	WorkDir   string
	ExePath   string
	Args      []string
	Env       map[string]string
	LogPath   string
}

func workspaceServiceID(workspacePath string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(workspacePath)))
	return hex.EncodeToString(sum[:6])
}

// splitServeSecrets moves sensitive tokens out of CLI arguments into environment
// variables so OS service definitions keep them out of process listings.
func splitServeSecrets(serveArgs []string) ([]string, map[string]string) {
	clean := make([]string, 0, len(serveArgs))
	env := map[string]string{}
	for i := 0; i < len(serveArgs); i++ {
		arg := serveArgs[i]
		switch {
		case arg == "--token" && i+1 < len(serveArgs):
			env["MCSERVERS_API_TOKEN"] = serveArgs[i+1]
			i++
		case strings.HasPrefix(arg, "--token="):
			env["MCSERVERS_API_TOKEN"] = strings.TrimPrefix(arg, "--token=")
		case arg == "--tunnel-token" && i+1 < len(serveArgs):
			env["CLOUDFLARE_TUNNEL_TOKEN"] = serveArgs[i+1]
			i++
		case strings.HasPrefix(arg, "--tunnel-token="):
			env["CLOUDFLARE_TUNNEL_TOKEN"] = strings.TrimPrefix(arg, "--tunnel-token=")
		default:
			clean = append(clean, arg)
		}
	}
	return clean, env
}

func (w Workspace) buildServeAutostartSpec(exePath string, serveArgs []string) serveAutostartSpec {
	cleanArgs, env := splitServeSecrets(serveArgs)
	args := make([]string, 0, 3+len(cleanArgs))
	args = append(args, "--dir", w.dir, "serve")
	args = append(args, cleanArgs...)
	return serveAutostartSpec{
		ServiceID: workspaceServiceID(w.dir),
		WorkDir:   w.dir,
		ExePath:   exePath,
		Args:      args,
		Env:       env,
		LogPath:   w.ServeLogPath(),
	}
}

func launchdLabel(serviceID string) string {
	return "io.github.d0whc3r.mcservers.serve." + serviceID
}

func launchdPlistContent(spec serveAutostartSpec, pathEnv string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0">` + "\n<dict>\n")
	fmt.Fprintf(&b, "\t<key>Label</key>\n\t<string>%s</string>\n", xmlEscape(launchdLabel(spec.ServiceID)))
	b.WriteString("\t<key>ProgramArguments</key>\n\t<array>\n")
	fmt.Fprintf(&b, "\t\t<string>%s</string>\n", xmlEscape(spec.ExePath))
	for _, arg := range spec.Args {
		fmt.Fprintf(&b, "\t\t<string>%s</string>\n", xmlEscape(arg))
	}
	b.WriteString("\t</array>\n")
	b.WriteString("\t<key>EnvironmentVariables</key>\n\t<dict>\n")
	if pathEnv != "" {
		fmt.Fprintf(&b, "\t\t<key>PATH</key>\n\t\t<string>%s</string>\n", xmlEscape(pathEnv))
	}
	for _, key := range []string{"MCSERVERS_API_TOKEN", "CLOUDFLARE_TUNNEL_TOKEN"} {
		if val := spec.Env[key]; val != "" {
			fmt.Fprintf(&b, "\t\t<key>%s</key>\n\t\t<string>%s</string>\n", key, xmlEscape(val))
		}
	}
	b.WriteString("\t</dict>\n")
	b.WriteString("\t<key>RunAtLoad</key>\n\t<true/>\n")
	b.WriteString("\t<key>KeepAlive</key>\n\t<true/>\n")
	fmt.Fprintf(&b, "\t<key>StandardOutPath</key>\n\t<string>%s</string>\n", xmlEscape(spec.LogPath))
	fmt.Fprintf(&b, "\t<key>StandardErrorPath</key>\n\t<string>%s</string>\n", xmlEscape(spec.LogPath))
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

func xmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

func systemdUnitName(serviceID string) string {
	return "mcservers-serve-" + serviceID + ".service"
}

func systemdUnitContent(spec serveAutostartSpec) string {
	var b strings.Builder
	b.WriteString("[Unit]\n")
	b.WriteString("Description=mcservers management API\n")
	b.WriteString("After=network-online.target\n\n")
	b.WriteString("[Service]\n")
	b.WriteString("Type=simple\n")
	execParts := make([]string, 0, 1+len(spec.Args))
	execParts = append(execParts, systemdQuote(spec.ExePath))
	for _, arg := range spec.Args {
		execParts = append(execParts, systemdQuote(arg))
	}
	fmt.Fprintf(&b, "ExecStart=%s\n", strings.Join(execParts, " "))
	for _, key := range []string{"MCSERVERS_API_TOKEN", "CLOUDFLARE_TUNNEL_TOKEN"} {
		if val := spec.Env[key]; val != "" {
			fmt.Fprintf(&b, "Environment=%s\n", systemdQuote(key+"="+val))
		}
	}
	b.WriteString("Restart=on-failure\n")
	b.WriteString("RestartSec=3\n")
	fmt.Fprintf(&b, "StandardOutput=append:%s\n", spec.LogPath)
	fmt.Fprintf(&b, "StandardError=append:%s\n\n", spec.LogPath)
	b.WriteString("[Install]\n")
	b.WriteString("WantedBy=default.target\n")
	return b.String()
}

func systemdQuote(s string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`).Replace(s)
	return `"` + escaped + `"`
}

func ensureDarwinPATH(current string) string {
	parts := []string{}
	seen := map[string]struct{}{}
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		parts = append(parts, p)
	}
	for p := range strings.SplitSeq(current, string(os.PathListSeparator)) {
		add(p)
	}
	// launchd defaults omit Homebrew/Docker/cloudflared binary directories.
	for _, fallback := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin"} {
		add(fallback)
	}
	return strings.Join(parts, string(os.PathListSeparator))
}
