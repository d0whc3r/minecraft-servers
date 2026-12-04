package standalone

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	minecraftservers "github.com/d0whc3r/minecraft-servers"
)

const (
	// DefaultPanelImage is the official GHCR web panel container image.
	DefaultPanelImage = "ghcr.io/d0whc3r/minecraft-servers/panel:latest"
	// DefaultPanelPort is the default host port published for the web panel.
	DefaultPanelPort = 3777
)

// PanelOptions configures how `mcservers panel start|restart` publishes the panel container.
type PanelOptions struct {
	Port        int
	BindAddress string
	Image       string
	User        string
	Password    string
	PublicView  bool
}

// PanelStart starts the self-hosted web panel container on the workspace Docker network.
func (w Workspace) PanelStart(ctx context.Context, opts PanelOptions, out io.Writer) error {
	return w.panelUp(ctx, opts, out, "up", "-d")
}

// PanelRestart recreates the self-hosted web panel container while keeping /data.
func (w Workspace) PanelRestart(ctx context.Context, opts PanelOptions, out io.Writer) error {
	return w.panelUp(ctx, opts, out, "up", "-d", "--force-recreate")
}

func (w Workspace) panelUp(ctx context.Context, opts PanelOptions, out io.Writer, args ...string) error {
	env, resolved, err := w.panelEnv(opts)
	if err != nil {
		return err
	}
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()

	if err := Doctor(ctx); err != nil {
		return err
	}
	if err := os.MkdirAll(env["PANEL_DATA_DIR"], 0o700); err != nil {
		return fmt.Errorf("create panel data directory: %w", err)
	}
	if _, err := dockerOutput(ctx, "network", "inspect", w.settings.Project); err != nil {
		if _, err := dockerOutput(ctx, "network", "create", w.settings.Project); err != nil {
			return err
		}
	}
	if err := w.compose(ctx, minecraftservers.PanelCompose, w.panelProject(), env, out, args...); err != nil {
		return err
	}
	fmt.Fprintf(out, "Web panel running at http://%s\n", net.JoinHostPort(resolved.BindAddress, strconv.Itoa(resolved.Port)))
	if resolved.Password == "" {
		fmt.Fprintln(out, "Check `mcservers panel logs` for the auto-generated admin password on first boot.")
	}
	return nil
}

// PanelStop stops the self-hosted web panel container while keeping its data.
func (w Workspace) PanelStop(ctx context.Context, out io.Writer) error {
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()
	env, _, err := w.panelEnv(PanelOptions{})
	if err != nil {
		return err
	}
	return w.compose(ctx, minecraftservers.PanelCompose, w.panelProject(), env, out, "stop")
}

// PanelStatus prints Compose status for the self-hosted web panel container.
func (w Workspace) PanelStatus(ctx context.Context, out io.Writer) error {
	env, _, err := w.panelEnv(PanelOptions{})
	if err != nil {
		return err
	}
	return w.compose(ctx, minecraftservers.PanelCompose, w.panelProject(), env, out, "ps", "--all")
}

// PanelLogs follows logs for the self-hosted web panel container.
func (w Workspace) PanelLogs(ctx context.Context, out io.Writer) error {
	env, _, err := w.panelEnv(PanelOptions{})
	if err != nil {
		return err
	}
	return w.compose(ctx, minecraftservers.PanelCompose, w.panelProject(), env, out, "logs", "--follow", "--tail", "100")
}

func (w Workspace) panelProject() string { return w.settings.Project + "-panel" }

func (w Workspace) panelEnv(opts PanelOptions) (map[string]string, PanelOptions, error) {
	resolved := opts
	if resolved.Port == 0 {
		resolved.Port = DefaultPanelPort
	}
	if resolved.Port < 1 || resolved.Port > 65535 {
		return nil, PanelOptions{}, errors.New("panel port must be between 1 and 65535")
	}
	resolved.BindAddress = strings.TrimSpace(resolved.BindAddress)
	if resolved.BindAddress == "" {
		resolved.BindAddress = w.settings.BindAddress
	}
	if net.ParseIP(resolved.BindAddress) == nil {
		return nil, PanelOptions{}, fmt.Errorf("invalid panel bind address %q: must be an IPv4 or IPv6 address", resolved.BindAddress)
	}
	resolved.Image = strings.TrimSpace(resolved.Image)
	if resolved.Image == "" {
		resolved.Image = DefaultPanelImage
	}
	resolved.User = strings.TrimSpace(resolved.User)
	if resolved.User == "" {
		resolved.User = "admin"
	}
	socket := os.Getenv("DOCKER_SOCKET")
	if socket == "" {
		if rt, bin, err := ResolveRuntime(); err == nil {
			socket = ResolveSocket(context.Background(), rt, bin)
		} else {
			socket = "/var/run/docker.sock"
		}
	}
	tz := os.Getenv("TZ")
	if tz == "" {
		tz = "UTC"
	}
	return map[string]string{
		"MC_NETWORK_NAME":       w.settings.Project,
		"PANEL_IMAGE":           resolved.Image,
		"PANEL_CONTAINER_NAME":  w.panelProject(),
		"PANEL_BIND_PREFIX":     bindPrefix(resolved.BindAddress),
		"PANEL_PORT":            strconv.Itoa(resolved.Port),
		"PANEL_DATA_DIR":        filepath.Join(w.dir, workspaceDir, "panel-data"),
		"ROUTER_CONTAINER_NAME": w.routerProject(),
		"DOCKER_SOCKET":         socket,
		"MCPANEL_USER":          resolved.User,
		"MCPANEL_PASSWORD":      resolved.Password,
		"MCPANEL_PUBLIC_VIEW":   strconv.FormatBool(resolved.PublicView),
		"TZ":                    tz,
	}, resolved, nil
}
