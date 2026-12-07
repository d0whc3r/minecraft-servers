package ui

import (
	"context"
	"time"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/app"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/backups"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/docker"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
)

// Service is everything the UI needs from the application layer. Declaring
// the interface here (where it is consumed) keeps the UI testable with a
// fake: no docker, no scripts, no filesystem.
type Service interface {
	Snapshot() ([]domain.Server, error)
	RunAction(action domain.Action, server string) (string, error)
	FollowLogs(ctx context.Context, server string, ch chan<- docker.LogLine)
	Rcon(ctx context.Context, server, command string) (string, error)
	Players(ctx context.Context, server string) (string, error)
	LatestBackup(server string) (backups.Backup, bool)
}

// CatalogProfile describes one official or local profile available to create a server.
type CatalogProfile struct {
	ID       string
	Source   string // "official" or "local"
	Revision string
	Type     string
	Version  string
	Memory   string
}

// Selector returns the qualified catalog selector, e.g. "official:vanilla".
func (p CatalogProfile) Selector() string {
	if p.Source == "" {
		return p.ID
	}
	return p.Source + ":" + p.ID
}

// ServeInfo reports the live status of the background management HTTP API.
type ServeInfo struct {
	Running        bool
	PID            int
	URL            string
	TunnelProvider string
	TunnelURL      string
	Token          string
	LogFile        string
}

// ServeOptions configures how the TUI starts `mcservers serve`.
type ServeOptions struct {
	Listen      string
	Tunnel      string // "none", "cloudflare", "cloudflare-named", "tailscale"
	TunnelToken string
}

// NetworkInfo describes the workspace mc-router network settings and detected LAN IPs.
type NetworkInfo struct {
	BindAddress string
	Port        int
	RouteDomain string
	LANIPs      []string
	// Saved settings from the tunnel and cloudflareDns blocks of workspace.json.
	// CLOUDFLARE_TUNNEL_TOKEN and CLOUDFLARE_DNS_API_TOKEN override the tokens.
	TunnelEnabled         bool
	TunnelProvider        string // a ServeOptions.Tunnel value
	ServeListen           string
	CloudflareTunnelToken string
	CloudflareDNSEnabled  bool
	CloudflareDNSAPIToken string
	CloudflareDNSTargetIP string
}

// ServerConfig holds the editable settings of an existing configured server (official or custom).
type ServerConfig struct {
	Name       string
	Source     string
	Type       string
	Version    string
	Memory     string
	MaxPlayers string
	Difficulty string
	MOTD       string
	OnlineMode string
	ExtraEnv   string
}

// PanelInfo reports the live status of the self-hosted Docker web panel.
type PanelInfo struct {
	Running bool
	Status  string
}

// ProfileEnvChange describes one key difference between a server's profile.env and the official catalog.
type ProfileEnvChange struct {
	Key         string
	Kind        string // "added", "changed", "removed"
	CurrentVal  string
	OfficialVal string
}

// OfficialUpdate reports available official catalog changes for an installed server.
type OfficialUpdate struct {
	ServerName      string
	ProfileID       string
	CurrentRevision string
	LatestRevision  string
	Changes         []ProfileEnvChange
}

// BackupArchive describes one backup archive for a server.
type BackupArchive struct {
	File        string
	SizeBytes   int64
	SizeHuman   string
	Modified    time.Time
	HasChecksum bool
}

// ServerBackupInfo holds pre-flight backup metadata for one server.
type ServerBackupInfo struct {
	Server      string
	DataBytes   int64
	DataHuman   string
	BackupCount int
	Backups     []BackupArchive
}

// RestoreItem specifies one server and backup archive to restore.
type RestoreItem struct {
	Server string
	File   string
}

// WorkspaceService is an optional capability interface implemented by
// standalone workspace adapters (and test fakes) to unlock interactive
// catalog creation, server editing/deletion, background serve + tunnels,
// network/IP/Cloudflare DNS configuration, panel control, catalog sync,
// doctor checks, local profile creation, and EULA onboarding directly inside the TUI.
type WorkspaceService interface {
	Initialized() bool
	InitWorkspace() error
	WorkspaceDir() string

	ListCatalog() ([]CatalogProfile, error)
	CreateServer(name, profileSelector string) (string, error)
	DeleteServer(name string) (string, error)
	GetServerConfig(name string) (ServerConfig, error)
	UpdateServerConfig(cfg ServerConfig) (string, error)
	SyncCatalog() (string, error)
	CheckOfficialUpdates() ([]OfficialUpdate, error)
	ApplyOfficialUpdate(serverName string) (string, error)
	Doctor() (string, error)

	ServeStatus() (ServeInfo, error)
	StartServe(opts ServeOptions) (ServeInfo, error)
	StopServe() (string, error)

	NetworkInfo() (NetworkInfo, error)
	UpdateNetwork(bindAddr string, port int, routeDomain string) (string, error)
	SyncCloudflareDNS(apiToken, routeDomain, ip string, port int) (string, error)
	SaveCloudflareDNS(enabled bool, apiToken, targetIP string) error

	PanelStatus() (PanelInfo, error)
	StartPanel() (string, error)
	StopPanel() (string, error)

	CreateLocalProfile(name, serverType, mcVersion, memory string) (string, error)

	ListServerBackups(servers []string) ([]ServerBackupInfo, error)
	BackupServers(servers []string, stopRunning bool) (string, error)
	RestoreServers(items []RestoreItem, stopRunning bool) (string, error)
}

// The concrete application services must keep satisfying the interface:
// the docker/scripts one and the kubernetes one (MCPANEL_RUNTIME).
var _ Service = app.Service{}
var _ Service = app.KubeService{}
