// Package tuiadapter adapts a standalone Workspace to the TUI's ui.Service
// and ui.WorkspaceService interfaces.
package tuiadapter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/backups"
	tuidocker "github.com/d0whc3r/minecraft-servers/apps/tui/pkg/docker"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/ui"
	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/panelapi"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

// Service implements ui.Service and ui.WorkspaceService backed by a standalone
// Workspace (no repo scripts required).
type Service struct {
	mu          sync.RWMutex
	Workspace   standalone.Workspace
	dir         string
	version     string
	initialized bool
	// statesFn overrides Docker state inspection in tests.
	statesFn func(context.Context) (map[string]standalone.ContainerInfo, error)
	// startServeFn overrides the background serve process in tests.
	startServeFn func(ws standalone.Workspace, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error)
}

var (
	_ ui.Service          = (*Service)(nil)
	_ ui.WorkspaceService = (*Service)(nil)
)

// New returns a TUI service wired to an already-initialized standalone Workspace.
func New(ws standalone.Workspace) *Service {
	return &Service{
		Workspace:   ws,
		dir:         ws.Dir(),
		version:     "dev",
		initialized: true,
	}
}

// OpenOrPending opens an initialized workspace, or returns a pending Service
// that lets the TUI run interactive EULA onboarding when the workspace does
// not exist yet.
func OpenOrPending(dir, version string) (*Service, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace path: %w", err)
	}
	ws, err := standalone.Open(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Service{
				dir:         abs,
				version:     version,
				initialized: false,
			}, nil
		}
		return nil, err
	}
	return &Service{
		Workspace:   ws,
		dir:         ws.Dir(),
		version:     version,
		initialized: true,
	}, nil
}

func (s *Service) workspace() standalone.Workspace {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Workspace
}

// Initialized reports whether the workspace has been initialized.
func (s *Service) Initialized() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.initialized || s.Workspace.Dir() != ""
}

// WorkspaceDir returns the absolute workspace directory path.
func (s *Service) WorkspaceDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.dir != "" {
		return s.dir
	}
	return s.Workspace.Dir()
}

// InitWorkspace initializes the workspace with EULA acceptance and opens it.
func (s *Service) InitWorkspace() error {
	dir := s.WorkspaceDir()
	if err := standalone.Init(dir); err != nil {
		return err
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.Workspace = ws
	s.dir = ws.Dir()
	s.initialized = true
	s.mu.Unlock()
	return nil
}

// Snapshot lists every server in the workspace merged with live Docker state.
func (s *Service) Snapshot() ([]domain.Server, error) {
	ws := s.workspace()
	instances, err := ws.ListInstances()
	if err != nil {
		return nil, err
	}
	configs := make([]domain.ServerConfig, 0, len(instances))
	for _, inst := range instances {
		configs = append(configs, domain.ServerConfig{
			Name:       inst.Name,
			Type:       inst.Type,
			Version:    inst.Version,
			Memory:     inst.Memory,
			RconEnable: inst.RconEnable,
		})
	}

	var rawStates map[string]standalone.ContainerInfo
	if s.statesFn != nil {
		rawStates, err = s.statesFn(context.Background())
	} else {
		rawStates, err = ws.ContainerStates(context.Background())
	}
	if err != nil {
		// Still render configured instances if Docker is unreachable; callers see absent state.
		rawStates = map[string]standalone.ContainerInfo{}
	}
	states := make(map[string]domain.ContainerState, len(rawStates))
	for name, info := range rawStates {
		states[name] = domain.ContainerState{
			State:  info.State,
			Health: info.Health,
			Status: info.Status,
			Route:  info.Route,
		}
	}
	return domain.Merge(configs, states, ws.RouteDomain()), nil
}

// RunAction runs a lifecycle or backup operation on one or all workspace servers.
func (s *Service) RunAction(action domain.Action, server string) (string, error) {
	ws := s.workspace()
	ctx, cancel := context.WithTimeout(context.Background(), action.Timeout())
	defer cancel()

	var buf bytes.Buffer
	switch action {
	case domain.ActionStart:
		err := ws.Start(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionStop:
		err := ws.Stop(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionRestart:
		err := ws.Restart(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionBackup:
		_, err := ws.Backup(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionStartAll:
		instances, err := ws.ListInstances()
		if err != nil {
			return "", err
		}
		for _, inst := range instances {
			if err := ws.Start(ctx, inst.Name, &buf); err != nil {
				return strings.TrimSpace(buf.String()), fmt.Errorf("start %s: %w", inst.Name, err)
			}
		}
		return strings.TrimSpace(buf.String()), nil
	case domain.ActionStopAll:
		instances, err := ws.ListInstances()
		if err != nil {
			return "", err
		}
		for _, inst := range instances {
			if err := ws.Stop(ctx, inst.Name, &buf); err != nil {
				return strings.TrimSpace(buf.String()), fmt.Errorf("stop %s: %w", inst.Name, err)
			}
		}
		return strings.TrimSpace(buf.String()), nil
	default:
		return "", fmt.Errorf("unsupported action %q", action)
	}
}

// FollowLogs streams container logs into ch until ctx is cancelled.
func (s *Service) FollowLogs(ctx context.Context, server string, ch chan<- tuidocker.LogLine) {
	defer close(ch)
	ws := s.workspace()
	err := ws.FollowContainerLogs(ctx, server, 400, func(line string) {
		select {
		case ch <- tuidocker.LogLine{Text: line}:
		case <-ctx.Done():
		}
	})
	if err != nil && ctx.Err() == nil {
		ch <- tuidocker.LogLine{Err: err}
	}
}

// Rcon sends one command to the server's RCON console.
func (s *Service) Rcon(ctx context.Context, server, command string) (string, error) {
	return s.workspace().Rcon(ctx, server, command)
}

// Players returns the raw `rcon-cli list` output.
func (s *Service) Players(ctx context.Context, server string) (string, error) {
	return s.workspace().Rcon(ctx, server, "list")
}

// LatestBackup returns the most recent backup archive for server.
func (s *Service) LatestBackup(server string) (backups.Backup, bool) {
	list, err := s.workspace().ListBackups(server)
	if err != nil || len(list) == 0 {
		return backups.Backup{}, false
	}
	latest := list[0]
	return backups.Backup{
		Name:    latest.File,
		ModTime: latest.Modified,
	}, true
}

// ListCatalog returns every official and local profile with parsed metadata.
func (s *Service) ListCatalog() ([]ui.CatalogProfile, error) {
	ver := s.version
	if ver == "" {
		ver = "dev"
	}
	cat, err := catalog.Open(s.WorkspaceDir(), ver)
	if err != nil {
		return nil, err
	}
	raw := cat.List()
	out := make([]ui.CatalogProfile, 0, len(raw))
	for _, p := range raw {
		env, _ := catalog.ParseEnv(p.Env)
		out = append(out, ui.CatalogProfile{
			ID:       p.ID,
			Source:   p.Source,
			Revision: p.Revision,
			Type:     env["TYPE"],
			Version:  env["VERSION"],
			Memory:   env["MEMORY"],
		})
	}
	return out, nil
}

// CreateServer creates a new server instance from a catalog profile selector.
func (s *Service) CreateServer(name, profileSelector string) (string, error) {
	ver := s.version
	if ver == "" {
		ver = "dev"
	}
	cat, err := catalog.Open(s.WorkspaceDir(), ver)
	if err != nil {
		return "", err
	}
	prof, err := cat.Resolve(profileSelector)
	if err != nil {
		return "", err
	}
	if err := s.workspace().Create(name, prof); err != nil {
		return "", err
	}
	return fmt.Sprintf("Created %s from %s:%s (%s).", name, prof.Source, prof.ID, prof.Revision), nil
}

// DeleteServer removes a stopped server instance from the workspace.
func (s *Service) DeleteServer(name string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := s.workspace().Delete(ctx, name); err != nil {
		return "", err
	}
	return fmt.Sprintf("Deleted server %s.", name), nil
}

// SyncCatalog downloads and verifies the latest official catalog bundle.
func (s *Service) SyncCatalog() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	rev, err := catalog.Sync(ctx, s.WorkspaceDir())
	if err != nil {
		return "", err
	}
	msg := fmt.Sprintf("Official catalog updated to %s.", rev)
	if updates, err := s.CheckOfficialUpdates(); err == nil && len(updates) > 0 {
		names := make([]string, 0, len(updates))
		for _, u := range updates {
			names = append(names, u.ServerName)
		}
		msg += fmt.Sprintf(" %d server(s) have official updates: %s (press u to review).", len(updates), strings.Join(names, ", "))
	}
	return msg, nil
}

// CheckOfficialUpdates compares installed official servers against the latest official catalog.
func (s *Service) CheckOfficialUpdates() ([]ui.OfficialUpdate, error) {
	ver := s.version
	if ver == "" {
		ver = "dev"
	}
	cat, err := catalog.Open(s.WorkspaceDir(), ver)
	if err != nil {
		return nil, err
	}
	raw, err := s.workspace().CheckOfficialUpdates(cat)
	if err != nil {
		return nil, err
	}
	out := make([]ui.OfficialUpdate, 0, len(raw))
	for _, u := range raw {
		changes := make([]ui.ProfileEnvChange, 0, len(u.Changes))
		for _, ch := range u.Changes {
			changes = append(changes, ui.ProfileEnvChange{
				Key:         ch.Key,
				Kind:        ch.Kind,
				CurrentVal:  ch.CurrentVal,
				OfficialVal: ch.OfficialVal,
			})
		}
		out = append(out, ui.OfficialUpdate{
			ServerName:      u.ServerName,
			ProfileID:       u.ProfileID,
			CurrentRevision: u.CurrentRevision,
			LatestRevision:  u.LatestRevision,
			Changes:         changes,
		})
	}
	return out, nil
}

// ApplyOfficialUpdate backs up profile.env (and world data when non-empty) and updates the server to the latest official profile.
func (s *Service) ApplyOfficialUpdate(serverName string) (string, error) {
	ws := s.workspace()
	inst, err := ws.Instance(serverName)
	if err != nil {
		return "", err
	}
	if inst.ProfileSource != "official" || inst.ProfileID == "" {
		return "", fmt.Errorf("server %s is not based on an official profile", serverName)
	}
	ver := s.version
	if ver == "" {
		ver = "dev"
	}
	cat, err := catalog.Open(s.WorkspaceDir(), ver)
	if err != nil {
		return "", err
	}
	official, err := cat.Resolve("official:" + inst.ProfileID)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var buf bytes.Buffer
	if _, err := ws.ApplyOfficialUpdate(ctx, serverName, official, &buf); err != nil {
		return strings.TrimSpace(buf.String()), err
	}
	return strings.TrimSpace(buf.String()), nil
}

// Doctor verifies container runtime and Compose availability.
func (s *Service) Doctor() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := standalone.Doctor(ctx); err != nil {
		return "", err
	}
	rt, _, _ := standalone.ResolveRuntime()
	return fmt.Sprintf("Container runtime (%s) and Compose are ready.", rt), nil
}

// ServeStatus reports whether the background management API is running.
func (s *Service) ServeStatus() (ui.ServeInfo, error) {
	state, running, err := s.workspace().ServeStatus()
	if err != nil || !running {
		return ui.ServeInfo{}, err
	}
	return ui.ServeInfo{
		Running:        true,
		PID:            state.PID,
		URL:            state.URL,
		TunnelProvider: state.TunnelProvider,
		TunnelURL:      state.TunnelURL,
		Token:          state.Token,
		LogFile:        state.LogFile,
	}, nil
}

// StartServe launches `mcservers serve` as a detached background process with optional tunnel support.
func (s *Service) StartServe(opts ui.ServeOptions) (ui.ServeInfo, error) {
	token, err := s.workspace().ServeToken()
	if err != nil {
		return ui.ServeInfo{}, err
	}
	if token == "" {
		if token, err = panelapi.GenerateToken(); err != nil {
			return ui.ServeInfo{}, err
		}
	}
	listenAddr := strings.TrimSpace(opts.Listen)
	if listenAddr == "" {
		listenAddr = "127.0.0.1:8080"
	}
	serveArgs := []string{
		"--listen", listenAddr,
		"--token", token,
		"--cors-origin", panelapi.DefaultCORSOrigin,
	}

	ws := s.workspace()
	saved := ws.Tunnel()
	saved.Listen = listenAddr
	tunnelMode := strings.ToLower(strings.TrimSpace(opts.Tunnel))
	providerLabel := ""
	switch tunnelMode {
	case "", standalone.TunnelNone:
		// Local / LAN only turns the tunnel off and keeps the saved provider and token.
		saved.Enabled = false
	case standalone.TunnelCloudflare:
		serveArgs = append(serveArgs, "--tunnel", standalone.TunnelCloudflare)
		providerLabel = standalone.TunnelCloudflare
	case standalone.TunnelCloudflareNamed:
		tunnelTok := strings.TrimSpace(opts.TunnelToken)
		if tunnelTok == "" {
			tunnelTok = ws.CloudflareTunnelToken()
		}
		if tunnelTok == "" {
			return ui.ServeInfo{}, errors.New("Cloudflare Named Tunnel requires a tunnel token")
		}
		if tunnelTok, err = standalone.ParseCloudflareTunnelToken(tunnelTok); err != nil {
			return ui.ServeInfo{}, err
		}
		serveArgs = append(serveArgs, "--tunnel", standalone.TunnelCloudflare, "--tunnel-token", tunnelTok)
		providerLabel = standalone.TunnelCloudflareNamed
		saved.CloudflareTunnelToken = tunnelTok
	case standalone.TunnelTailscale:
		serveArgs = append(serveArgs, "--tunnel", standalone.TunnelTailscale)
		providerLabel = standalone.TunnelTailscale
	default:
		return ui.ServeInfo{}, fmt.Errorf("unsupported tunnel mode %q", opts.Tunnel)
	}
	if providerLabel != "" {
		saved.Enabled = true
		saved.Provider = tunnelMode
	}

	start := func(ws standalone.Workspace, serveArgs []string, listenAddr, token, providerLabel string) (standalone.ServeState, error) {
		return ws.StartServeDaemonWithTunnel("", serveArgs, listenAddr, token, providerLabel)
	}
	if s.startServeFn != nil {
		start = s.startServeFn
	}
	state, err := start(ws, serveArgs, listenAddr, token, providerLabel)
	if err != nil {
		return ui.ServeInfo{}, err
	}
	if err := s.saveTunnel(saved); err != nil {
		return ui.ServeInfo{}, fmt.Errorf("management API started, but saving the tunnel settings failed: %w", err)
	}
	return ui.ServeInfo{
		Running:        true,
		PID:            state.PID,
		URL:            state.URL,
		TunnelProvider: state.TunnelProvider,
		TunnelURL:      state.TunnelURL,
		Token:          state.Token,
		LogFile:        state.LogFile,
	}, nil
}

// GetServerConfig loads editable profile settings for an existing official or custom server.
func (s *Service) GetServerConfig(name string) (ui.ServerConfig, error) {
	edit, err := s.workspace().ReadServerConfig(name)
	if err != nil {
		return ui.ServerConfig{}, err
	}
	return ui.ServerConfig{
		Name:       edit.Name,
		Source:     edit.Source,
		Type:       edit.Type,
		Version:    edit.Version,
		Memory:     edit.Memory,
		MaxPlayers: edit.MaxPlayers,
		Difficulty: edit.Difficulty,
		MOTD:       edit.MOTD,
		OnlineMode: edit.OnlineMode,
		ExtraEnv:   edit.ExtraEnv,
	}, nil
}

// UpdateServerConfig saves edited profile settings for an existing official or custom server.
func (s *Service) UpdateServerConfig(cfg ui.ServerConfig) (string, error) {
	if err := s.workspace().UpdateServerConfig(cfg.Name, standalone.ServerConfigEdit{
		Name:       cfg.Name,
		Version:    cfg.Version,
		Memory:     cfg.Memory,
		MaxPlayers: cfg.MaxPlayers,
		Difficulty: cfg.Difficulty,
		MOTD:       cfg.MOTD,
		OnlineMode: cfg.OnlineMode,
		ExtraEnv:   cfg.ExtraEnv,
	}); err != nil {
		return "", err
	}
	return fmt.Sprintf("Updated %s/profile.env. Restart the server if running to apply changes.", cfg.Name), nil
}

// NetworkInfo returns the workspace mc-router settings and detected LAN IPv4 addresses.
func (s *Service) NetworkInfo() (ui.NetworkInfo, error) {
	ws := s.workspace()
	netCfg := ws.Network()
	lanIPs, _ := standalone.DetectLANIPs()
	return ui.NetworkInfo{
		BindAddress:           netCfg.BindAddress,
		Port:                  netCfg.Port,
		RouteDomain:           netCfg.RouteDomain,
		LANIPs:                lanIPs,
		TunnelEnabled:         ws.Tunnel().Enabled,
		TunnelProvider:        ws.Tunnel().Provider,
		ServeListen:           ws.Tunnel().Listen,
		CloudflareTunnelToken: ws.CloudflareTunnelToken(),
		CloudflareDNSEnabled:  ws.CloudflareDNS().Enabled,
		CloudflareDNSAPIToken: ws.CloudflareDNSAPIToken(),
		CloudflareDNSTargetIP: ws.CloudflareDNS().TargetIP,
	}, nil
}

// UpdateNetwork persists updated bind address, port, and route domain in workspace.json.
func (s *Service) UpdateNetwork(bindAddr string, port int, routeDomain string) (string, error) {
	ws := s.workspace()
	if err := ws.UpdateNetwork(standalone.NetworkConfig{
		BindAddress: bindAddr,
		Port:        port,
		RouteDomain: routeDomain,
	}); err != nil {
		return "", err
	}
	s.mu.Lock()
	s.Workspace = ws
	s.mu.Unlock()
	return fmt.Sprintf("Network updated: bind=%s port=%d domain=%s (restart running servers/router to apply).", ws.BindAddress(), ws.Port(), ws.RouteDomain()), nil
}

// SyncCloudflareDNS upserts DNS-only (grey-cloud) A records and optional SRV record in Cloudflare.
func (s *Service) SyncCloudflareDNS(apiToken, routeDomain, ip string, port int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := standalone.SyncCloudflareDNS(ctx, standalone.CloudflareDNSRequest{
		APIToken:    apiToken,
		RouteDomain: routeDomain,
		IP:          ip,
		Port:        port,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Cloudflare DNS synced (zone %s, IP %s):\n%s", res.ZoneName, res.IP, strings.Join(res.Records, "\n")), nil
}

// SaveCloudflareDNS writes the cloudflareDns block of workspace.json.
func (s *Service) SaveCloudflareDNS(enabled bool, apiToken, targetIP string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Workspace.SaveCloudflareDNS(standalone.CloudflareDNSConfig{Enabled: enabled, APIToken: apiToken, TargetIP: targetIP})
}

// saveTunnel writes the tunnel block of workspace.json and keeps the cached workspace in step.
func (s *Service) saveTunnel(cfg standalone.TunnelConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Workspace.SaveTunnel(cfg)
}

// StopServe stops the background management API if running.
func (s *Service) StopServe() (string, error) {
	state, stopped, err := s.workspace().StopServe()
	if err != nil {
		return "", err
	}
	if !stopped {
		return "Management API is not running.", nil
	}
	return fmt.Sprintf("Stopped management API (PID %d).", state.PID), nil
}

// PanelStatus inspects whether the self-hosted web panel container is running.
func (s *Service) PanelStatus() (ui.PanelInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var buf bytes.Buffer
	if err := s.workspace().PanelStatus(ctx, &buf); err != nil {
		return ui.PanelInfo{}, err
	}
	out := strings.TrimSpace(buf.String())
	lower := strings.ToLower(out)
	running := strings.Contains(lower, "up ") || strings.Contains(lower, "running")
	return ui.PanelInfo{Running: running, Status: out}, nil
}

// StartPanel deploys the self-hosted web panel container with default options.
func (s *Service) StartPanel() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var buf bytes.Buffer
	err := s.workspace().PanelStart(ctx, standalone.PanelOptions{
		Port:       standalone.DefaultPanelPort,
		Image:      standalone.DefaultPanelImage,
		User:       "admin",
		PublicView: true,
	}, &buf)
	return strings.TrimSpace(buf.String()), err
}

// StopPanel stops the self-hosted web panel container.
func (s *Service) StopPanel() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var buf bytes.Buffer
	err := s.workspace().PanelStop(ctx, &buf)
	return strings.TrimSpace(buf.String()), err
}

// CreateLocalProfile renders and writes a new custom profile in profiles/<name>.env.
func (s *Service) CreateLocalProfile(name, serverType, mcVersion, memory string) (string, error) {
	rendered, err := catalog.RenderProfile(catalog.ProfileSpec{
		Name:    name,
		Type:    serverType,
		Version: mcVersion,
		Memory:  memory,
	})
	if err != nil {
		return "", err
	}
	path, err := catalog.WriteLocalProfile(s.WorkspaceDir(), name, rendered, false)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Created local profile local:%s (%s).", name, path), nil
}

// ListServerBackups returns data size and existing backup archives for the named
// servers, or for all workspace servers when servers is empty.
func (s *Service) ListServerBackups(servers []string) ([]ui.ServerBackupInfo, error) {
	ws := s.workspace()
	names := servers
	if len(names) == 0 {
		instances, err := ws.ListInstances()
		if err != nil {
			return nil, err
		}
		names = make([]string, 0, len(instances))
		for _, inst := range instances {
			names = append(names, inst.Name)
		}
	}
	out := make([]ui.ServerBackupInfo, 0, len(names))
	for _, name := range names {
		dataSize, err := ws.ServerDataSize(name)
		if err != nil {
			return nil, fmt.Errorf("inspect %s data size: %w", name, err)
		}
		list, err := ws.ListBackups(name)
		if err != nil {
			return nil, fmt.Errorf("list backups for %s: %w", name, err)
		}
		archives := make([]ui.BackupArchive, 0, len(list))
		for _, b := range list {
			archives = append(archives, ui.BackupArchive{
				File:        b.File,
				SizeBytes:   b.SizeBytes,
				SizeHuman:   standalone.FormatBytes(b.SizeBytes),
				Modified:    b.Modified,
				HasChecksum: b.HasChecksum,
			})
		}
		out = append(out, ui.ServerBackupInfo{
			Server:      name,
			DataBytes:   dataSize,
			DataHuman:   standalone.FormatBytes(dataSize),
			BackupCount: len(archives),
			Backups:     archives,
		})
	}
	return out, nil
}

// BackupServers creates backups for one or more servers. When stopRunning is true,
// running servers are stopped before backup and restarted afterwards.
func (s *Service) BackupServers(servers []string, stopRunning bool) (string, error) {
	if len(servers) == 0 {
		return "", errors.New("no servers selected for backup")
	}
	ws := s.workspace()
	ctx, cancel := context.WithTimeout(context.Background(), domain.TimeoutBackup*time.Duration(len(servers)))
	defer cancel()

	var states map[string]standalone.ContainerInfo
	if stopRunning {
		if s.statesFn != nil {
			states, _ = s.statesFn(ctx)
		} else {
			states, _ = ws.ContainerStates(ctx)
		}
	}

	var buf bytes.Buffer
	var failed []string
	succeeded := 0
	for _, name := range servers {
		st := states[name]
		wasRunning := stopRunning && (st.State == "running" || st.State == "restarting")
		if wasRunning {
			fmt.Fprintf(&buf, "Stopping %s before backup...\n", name)
			if err := ws.Stop(ctx, name, &buf); err != nil {
				fmt.Fprintf(&buf, "Error stopping %s: %v\n", name, err)
				failed = append(failed, name)
				continue
			}
		}
		info, backupErr := ws.Backup(ctx, name, &buf)
		if wasRunning {
			fmt.Fprintf(&buf, "Restarting %s...\n", name)
			if startErr := ws.Start(ctx, name, &buf); startErr != nil {
				fmt.Fprintf(&buf, "Error restarting %s: %v\n", name, startErr)
				if backupErr == nil {
					backupErr = fmt.Errorf("restart after backup: %w", startErr)
				}
			}
		}
		if backupErr != nil {
			fmt.Fprintf(&buf, "Error backing up %s: %v\n", name, backupErr)
			failed = append(failed, name)
			continue
		}
		succeeded++
		fmt.Fprintf(&buf, "Backed up %s -> %s (%s)\n", name, info.File, standalone.FormatBytes(info.SizeBytes))
	}
	if len(failed) > 0 {
		return strings.TrimSpace(buf.String()), fmt.Errorf("backup failed for %s (%d succeeded)", strings.Join(failed, ", "), succeeded)
	}
	return strings.TrimSpace(buf.String()), nil
}

// RestoreServers verifies checksums and restores one or more server backups.
// When stopRunning is true, running servers are stopped before restore and restarted afterwards.
func (s *Service) RestoreServers(items []ui.RestoreItem, stopRunning bool) (string, error) {
	if len(items) == 0 {
		return "", errors.New("no backups selected for restore")
	}
	ws := s.workspace()
	ctx, cancel := context.WithTimeout(context.Background(), domain.TimeoutBackup*time.Duration(len(items)))
	defer cancel()

	var states map[string]standalone.ContainerInfo
	if s.statesFn != nil {
		states, _ = s.statesFn(ctx)
	} else {
		states, _ = ws.ContainerStates(ctx)
	}

	// Pre-verify checksums and running state before mutating any server.
	for _, item := range items {
		if _, err := ws.VerifyBackupChecksum(item.Server, item.File); err != nil {
			return "", fmt.Errorf("%s: %w", item.Server, err)
		}
		st := states[item.Server]
		if (st.State == "running" || st.State == "restarting") && !stopRunning {
			return "", fmt.Errorf("server %s is running; stop it first or enable stop-and-restart", item.Server)
		}
	}

	var buf bytes.Buffer
	var failed []string
	succeeded := 0
	for _, item := range items {
		st := states[item.Server]
		wasRunning := stopRunning && (st.State == "running" || st.State == "restarting")
		if wasRunning {
			fmt.Fprintf(&buf, "Stopping %s before restore...\n", item.Server)
			if err := ws.Stop(ctx, item.Server, &buf); err != nil {
				fmt.Fprintf(&buf, "Error stopping %s: %v\n", item.Server, err)
				failed = append(failed, item.Server)
				continue
			}
		}
		restoreErr := ws.RestoreBackup(ctx, item.Server, item.File, &buf)
		if wasRunning {
			fmt.Fprintf(&buf, "Restarting %s...\n", item.Server)
			if startErr := ws.Start(ctx, item.Server, &buf); startErr != nil {
				fmt.Fprintf(&buf, "Error restarting %s: %v\n", item.Server, startErr)
				if restoreErr == nil {
					restoreErr = fmt.Errorf("restart after restore: %w", startErr)
				}
			}
		}
		if restoreErr != nil {
			fmt.Fprintf(&buf, "Error restoring %s: %v\n", item.Server, restoreErr)
			failed = append(failed, item.Server)
			continue
		}
		succeeded++
	}
	if len(failed) > 0 {
		return strings.TrimSpace(buf.String()), fmt.Errorf("restore failed for %s (%d succeeded)", strings.Join(failed, ", "), succeeded)
	}
	return strings.TrimSpace(buf.String()), nil
}
