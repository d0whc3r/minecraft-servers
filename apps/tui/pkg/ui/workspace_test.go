package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

type fakeWorkspaceService struct {
	*fakeService

	initialized bool
	dir         string
	initErr     error

	catalog    []CatalogProfile
	catalogErr error

	createdName     string
	createdSelector string
	createErr       error

	deletedName string
	deleteErr   error

	syncErr   error
	doctorOut string
	doctorErr error

	serve         ServeInfo
	startServe    ServeInfo
	lastServeOpts ServeOptions
	serveErr      error

	network        NetworkInfo
	updatedNetwork string
	cfSynced       string
	savedDNS       string

	serverCfg     ServerConfig
	updatedServer ServerConfig

	officialUpdates []OfficialUpdate
	appliedUpdate   string

	panel    PanelInfo
	panelErr error

	createdProfile string
	profileErr     error

	backupInfos      []ServerBackupInfo
	backupInfosErr   error
	backedUpServers  []string
	backedUpStop     bool
	backupServersErr error
	restoredItems    []RestoreItem
	restoredStop     bool
	restoreErr       error
}

func newFakeWorkspaceService(initialized bool) *fakeWorkspaceService {
	return &fakeWorkspaceService{
		fakeService: newFakeService(sampleServers(), nil),
		initialized: initialized,
		dir:         "/tmp/mc-workspace",
		catalog: []CatalogProfile{
			{ID: "vanilla", Source: "official", Revision: "v1.0.0", Type: "VANILLA", Version: "1.21.4", Memory: "4G"},
			{ID: "all-the-mods-10", Source: "official", Revision: "v1.0.0", Type: "AUTO_CURSEFORGE", Version: "1.21.1", Memory: "8G"},
			{ID: "custom-paper", Source: "local", Revision: "sha256:abc", Type: "PAPER", Version: "1.21.4", Memory: "4G"},
		},
		doctorOut: "Container runtime (docker) and Compose are ready.",
		startServe: ServeInfo{
			Running:        true,
			PID:            4242,
			URL:            "http://127.0.0.1:8080",
			TunnelProvider: "cloudflare",
			TunnelURL:      "https://mc-demo.trycloudflare.com",
			Token:          "tok-xyz-123",
			LogFile:        "/tmp/mc-workspace/.mcservers/serve.log",
		},
		network: NetworkInfo{
			BindAddress: "127.0.0.1",
			Port:        25565,
			RouteDomain: "localhost",
			LANIPs:      []string{"192.168.1.42", "10.0.0.5"},
		},
		serverCfg: ServerConfig{
			Name:       "vanilla",
			Source:     "official",
			Type:       "PAPER",
			Version:    "1.21.4",
			Memory:     "2G",
			MaxPlayers: "20",
			Difficulty: "normal",
			MOTD:       "Vanilla Server",
			OnlineMode: "true",
		},
	}
}

func (f *fakeWorkspaceService) Initialized() bool    { return f.initialized }
func (f *fakeWorkspaceService) WorkspaceDir() string { return f.dir }
func (f *fakeWorkspaceService) InitWorkspace() error {
	if f.initErr != nil {
		return f.initErr
	}
	f.initialized = true
	return nil
}
func (f *fakeWorkspaceService) ListCatalog() ([]CatalogProfile, error) {
	return f.catalog, f.catalogErr
}
func (f *fakeWorkspaceService) CreateServer(name, selector string) (string, error) {
	f.createdName = name
	f.createdSelector = selector
	if f.createErr != nil {
		return "", f.createErr
	}
	return "Created " + name + " from " + selector, nil
}
func (f *fakeWorkspaceService) DeleteServer(name string) (string, error) {
	f.deletedName = name
	if f.deleteErr != nil {
		return "", f.deleteErr
	}
	return "Deleted " + name, nil
}
func (f *fakeWorkspaceService) SyncCatalog() (string, error) {
	if f.syncErr != nil {
		return "", f.syncErr
	}
	return "Official catalog updated to v1.1.0.", nil
}
func (f *fakeWorkspaceService) Doctor() (string, error) {
	return f.doctorOut, f.doctorErr
}
func (f *fakeWorkspaceService) ServeStatus() (ServeInfo, error) { return f.serve, nil }
func (f *fakeWorkspaceService) StartServe(opts ServeOptions) (ServeInfo, error) {
	f.lastServeOpts = opts
	if f.serveErr != nil {
		return ServeInfo{}, f.serveErr
	}
	f.serve = f.startServe
	if opts.Tunnel != "" && opts.Tunnel != "none" {
		f.serve.TunnelProvider = opts.Tunnel
	} else {
		f.serve.TunnelProvider = ""
		f.serve.TunnelURL = ""
	}
	return f.serve, nil
}
func (f *fakeWorkspaceService) NetworkInfo() (NetworkInfo, error) { return f.network, nil }
func (f *fakeWorkspaceService) UpdateNetwork(bindAddr string, port int, routeDomain string) (string, error) {
	f.network.BindAddress = bindAddr
	f.network.Port = port
	f.network.RouteDomain = routeDomain
	f.updatedNetwork = bindAddr + ":" + routeDomain
	return "Network updated.", nil
}
func (f *fakeWorkspaceService) SaveCloudflareDNS(enabled bool, apiToken, targetIP string) error {
	f.savedDNS = fmt.Sprintf("%t:%s:%s", enabled, apiToken, targetIP)
	return nil
}
func (f *fakeWorkspaceService) SyncCloudflareDNS(apiToken, routeDomain, ip string, port int) (string, error) {
	f.cfSynced = routeDomain + ":" + ip
	return "Cloudflare DNS synced.", nil
}
func (f *fakeWorkspaceService) GetServerConfig(name string) (ServerConfig, error) {
	cfg := f.serverCfg
	cfg.Name = name
	return cfg, nil
}
func (f *fakeWorkspaceService) UpdateServerConfig(cfg ServerConfig) (string, error) {
	f.updatedServer = cfg
	return "Updated " + cfg.Name, nil
}
func (f *fakeWorkspaceService) CheckOfficialUpdates() ([]OfficialUpdate, error) {
	return f.officialUpdates, nil
}
func (f *fakeWorkspaceService) ApplyOfficialUpdate(serverName string) (string, error) {
	f.appliedUpdate = serverName
	f.officialUpdates = nil
	return "Backed up and updated " + serverName, nil
}
func (f *fakeWorkspaceService) StopServe() (string, error) {
	if f.serveErr != nil {
		return "", f.serveErr
	}
	f.serve = ServeInfo{}
	return "Stopped management API.", nil
}
func (f *fakeWorkspaceService) PanelStatus() (PanelInfo, error) { return f.panel, nil }
func (f *fakeWorkspaceService) StartPanel() (string, error) {
	if f.panelErr != nil {
		return "", f.panelErr
	}
	f.panel = PanelInfo{Running: true, Status: "Up 2s"}
	return "Web panel running at http://127.0.0.1:3777", nil
}
func (f *fakeWorkspaceService) StopPanel() (string, error) {
	if f.panelErr != nil {
		return "", f.panelErr
	}
	f.panel = PanelInfo{}
	return "Web panel stopped.", nil
}
func (f *fakeWorkspaceService) CreateLocalProfile(name, serverType, mcVersion, memory string) (string, error) {
	if f.profileErr != nil {
		return "", f.profileErr
	}
	f.createdProfile = name + ":" + serverType + ":" + mcVersion + ":" + memory
	return "Created local profile local:" + name, nil
}
func (f *fakeWorkspaceService) ListServerBackups(servers []string) ([]ServerBackupInfo, error) {
	if f.backupInfosErr != nil {
		return nil, f.backupInfosErr
	}
	if len(servers) == 0 {
		return f.backupInfos, nil
	}
	want := make(map[string]bool, len(servers))
	for _, s := range servers {
		want[s] = true
	}
	var out []ServerBackupInfo
	for _, info := range f.backupInfos {
		if want[info.Server] {
			out = append(out, info)
		}
	}
	return out, nil
}
func (f *fakeWorkspaceService) BackupServers(servers []string, stopRunning bool) (string, error) {
	f.backedUpServers = append([]string(nil), servers...)
	f.backedUpStop = stopRunning
	if f.backupServersErr != nil {
		return "", f.backupServersErr
	}
	return fmt.Sprintf("Backed up %d server(s): %s", len(servers), strings.Join(servers, ", ")), nil
}
func (f *fakeWorkspaceService) RestoreServers(items []RestoreItem, stopRunning bool) (string, error) {
	f.restoredItems = append([]RestoreItem(nil), items...)
	f.restoredStop = stopRunning
	if f.restoreErr != nil {
		return "", f.restoreErr
	}
	return fmt.Sprintf("Restored %d server(s)", len(items)), nil
}

func TestOnboardingFlow(t *testing.T) {
	ws := newFakeWorkspaceService(false)
	m := resized(New(ws), 100, 28)

	if m.mode != viewOnboarding {
		t.Fatalf("mode = %v, want viewOnboarding", m.mode)
	}
	out := plain(m.render())
	if !strings.Contains(out, "MinecraftEULA") || !strings.Contains(out, "/tmp/mc-workspace") {
		t.Fatalf("onboarding view missing EULA or workspace dir:\n%s", out)
	}

	// Error path keeps user on onboarding with inline error.
	ws.initErr = errors.New("permission denied")
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected initWorkspaceCmd on enter")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.mode != viewOnboarding || m.onboardErr == nil {
		t.Fatalf("expected to stay on onboarding with error, mode=%v err=%v", m.mode, m.onboardErr)
	}
	if !strings.Contains(plain(m.render()), "permission denied") {
		t.Fatal("expected error text rendered in onboarding view")
	}

	// Success path transitions to dashboard.
	ws.initErr = nil
	next, cmd = m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m = next.(Model)
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.mode != viewTable {
		t.Fatalf("mode = %v, want viewTable after init", m.mode)
	}
	if !ws.initialized {
		t.Fatal("expected workspace to be marked initialized")
	}
}

func TestCatalogCreateAndStartFlow(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	m := resized(sampleModelWith(ws), 120, 30)

	// Open catalog with 'n'.
	next, _ := m.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	m = next.(Model)
	if m.mode != viewCatalog {
		t.Fatalf("mode = %v, want viewCatalog", m.mode)
	}
	// Deliver catalogLoadedMsg.
	next, _ = m.Update(catalogLoadedMsg{profiles: ws.catalog})
	m = next.(Model)
	if got := len(m.visibleCatalog()); got != 3 {
		t.Fatalf("visibleCatalog = %d, want 3", got)
	}

	// Filter for "vanilla" and press enter to go to Step 1.
	m.catFilter.SetValue("vanilla")
	m.clampCatalogCursor()
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if m.catStep != 1 || m.catName.Value() != "vanilla" {
		t.Fatalf("expected step 1 with pre-filled name 'vanilla', step=%d name=%q", m.catStep, m.catName.Value())
	}

	// Error path: empty name is rejected inline.
	m.catName.SetValue("   ")
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if m.catErr == nil {
		t.Fatal("expected inline error for empty server name")
	}

	// Success path: Create & Start with enter.
	m.catName.SetValue("my-vanilla")
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected createServerCmd")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.mode != viewTable {
		t.Fatalf("expected return to viewTable after create, got %v", m.mode)
	}
	if ws.createdName != "my-vanilla" || ws.createdSelector != "official:vanilla" {
		t.Fatalf("created (%q, %q), want (my-vanilla, official:vanilla)", ws.createdName, ws.createdSelector)
	}
	if _, busy := m.busy["my-vanilla"]; !busy {
		t.Fatal("expected enter (Create & Start) to chain ActionStart immediately")
	}
}

func TestDeleteServerFlow(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	m := resized(sampleModelWith(ws), 120, 30)

	// Cursor 0 is rlcraft (running): deleting a running server must be blocked.
	next, _ := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	m = next.(Model)
	if m.confirm != nil {
		t.Fatal("must not open delete confirm for a running server")
	}
	if !m.toastErr || !strings.Contains(m.toast, "stop rlcraft before deleting") {
		t.Fatalf("expected stop-first error toast, got %q", m.toast)
	}

	// Cursor 1 is vanilla (exited): d opens confirmation, y executes DeleteServer.
	m.cursor = 1
	next, _ = m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	m = next.(Model)
	if m.confirm == nil || m.confirm.deleteServer != "vanilla" {
		t.Fatalf("expected delete confirmation for vanilla, got %+v", m.confirm)
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected deleteServerCmd after confirming")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if ws.deletedName != "vanilla" {
		t.Fatalf("deletedName = %q, want vanilla", ws.deletedName)
	}
	if !strings.Contains(m.toast, "deleted vanilla") {
		t.Fatalf("expected deleted toast, got %q", m.toast)
	}
}

func TestWorkspaceToolsFlow(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	m := resized(sampleModelWith(ws), 120, 30)

	// Open Workspace Tools with 'w'.
	next, _ := m.Update(tea.KeyPressMsg{Code: 'w', Text: "w"})
	m = next.(Model)
	if m.mode != viewTools {
		t.Fatalf("mode = %v, want viewTools", m.mode)
	}

	// Press '1' to open the Serve & Tunnel picker, select Cloudflare Quick Tunnel, and start.
	next, _ = m.Update(tea.KeyPressMsg{Code: '1', Text: "1"})
	m = next.(Model)
	if !m.serveFormOpen {
		t.Fatal("expected serve tunnel form open")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = next.(Model)
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected startServeCmd")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if ws.lastServeOpts.Tunnel != "cloudflare" {
		t.Fatalf("expected cloudflare tunnel option, got %+v", ws.lastServeOpts)
	}
	if !m.serveInfo.Running || m.serveInfo.Token != "tok-xyz-123" {
		t.Fatalf("expected serveInfo running with token, got %+v", m.serveInfo)
	}
	rendered := plain(m.render())
	if !strings.Contains(rendered, "tok-xyz-123") || !strings.Contains(rendered, "trycloudflare.com") {
		t.Fatalf("tools view should display active Bearer token and tunnel URL:\n%s", rendered)
	}

	// Closing tools returns to table where header displays API badge.
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if !strings.Contains(plain(m.headerView()), "API ●") {
		t.Fatalf("header should display API badge while serve runs: %q", plain(m.headerView()))
	}

	// Re-open tools and run local profile form ('7').
	next, _ = m.Update(tea.KeyPressMsg{Code: 'w', Text: "w"})
	m = next.(Model)
	next, _ = m.Update(tea.KeyPressMsg{Code: '7', Text: "7"})
	m = next.(Model)
	if !m.profFormOpen {
		t.Fatal("expected local profile form open")
	}
	// Empty name validation error.
	next, _ = m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	m = next.(Model)
	if m.profErr == "" {
		t.Fatal("expected validation error for empty profile name")
	}
	// Valid submission.
	m.profInputs[0].SetValue("my-paper")
	next, cmd = m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected profile creation command")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if ws.createdProfile != "my-paper:PAPER:1.21.4:4G" {
		t.Fatalf("createdProfile = %q, want my-paper:PAPER:1.21.4:4G", ws.createdProfile)
	}
}

func TestNetworkNipIOAndCloudflareSyncFlow(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	m := resized(sampleModelWith(ws), 120, 30)

	// Open tools and load network info.
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'w', Text: "w"})
	m = next.(Model)
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next.(Model)
	}

	// Press '2' to open Network & Routing modal.
	next, _ = m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = next.(Model)
	if !m.netFormOpen {
		t.Fatal("expected network form open")
	}

	// Press F2 to auto-fill LAN nip.io preset.
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	m = next.(Model)
	if m.netInputs[0].Value() != "0.0.0.0" || m.netInputs[2].Value() != "192.168.1.42.nip.io" {
		t.Fatalf("unexpected nip.io preset values: bind=%q domain=%q", m.netInputs[0].Value(), m.netInputs[2].Value())
	}

	// Set custom Cloudflare domain + DNS token and submit.
	m.netInputs[2].SetValue("mc.example.com")
	m.netInputs[3].SetValue("cf-token-123")
	m.netInputs[4].SetValue("203.0.113.10")
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	m = next.(Model)
	if !m.netDNSEnabled {
		t.Fatal("expected F4 to turn Cloudflare DNS sync on")
	}
	next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected update network command")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if ws.updatedNetwork != "0.0.0.0:mc.example.com" {
		t.Fatalf("updatedNetwork = %q, want 0.0.0.0:mc.example.com", ws.updatedNetwork)
	}
	if ws.cfSynced != "mc.example.com:203.0.113.10" {
		t.Fatalf("cfSynced = %q, want mc.example.com:203.0.113.10", ws.cfSynced)
	}
	if ws.savedDNS != "true:cf-token-123:203.0.113.10" {
		t.Fatalf("savedDNS = %q, want the enabled settings", ws.savedDNS)
	}
}

func TestNetworkFormTurnsCloudflareDNSOff(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	ws.network.CloudflareDNSEnabled = true
	ws.network.CloudflareDNSAPIToken = "saved-dns"
	ws.network.CloudflareDNSTargetIP = "203.0.113.10"
	m := resized(sampleModelWith(ws), 120, 30)
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'w', Text: "w"})
	m = next.(Model)
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next.(Model)
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = next.(Model)
	if !m.netDNSEnabled {
		t.Fatal("expected the saved enabled switch")
	}

	// Turning it on without a token is refused.
	m.netInputs[3].SetValue("")
	next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd != nil || !strings.Contains(m.netErr, "API token") {
		t.Fatalf("expected a missing token error, got %q", m.netErr)
	}

	m.netInputs[3].SetValue("saved-dns")
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	m = next.(Model)
	next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected update network command")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if ws.cfSynced != "" {
		t.Fatalf("cfSynced = %q, want no sync while the switch is off", ws.cfSynced)
	}
	if ws.savedDNS != "false:saved-dns:203.0.113.10" {
		t.Fatalf("savedDNS = %q, want the token and IP kept with the switch off", ws.savedDNS)
	}
}

func TestEditServerFlow(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	m := resized(sampleModelWith(ws), 120, 30)

	// Press 'e' on selected server to open edit modal.
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	m = next.(Model)
	if m.mode != viewEditServer || cmd == nil {
		t.Fatalf("expected viewEditServer with load cmd, mode=%v cmd=%v", m.mode, cmd)
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if !m.editLoaded || m.editInputs[0].Value() != "2G" {
		t.Fatalf("expected loaded server config, loaded=%v mem=%q", m.editLoaded, m.editInputs[0].Value())
	}

	// Update memory and MOTD, then save.
	m.editInputs[0].SetValue("6G")
	m.editInputs[4].SetValue("Edited Official Server")
	next, cmd = m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected save command")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.mode != viewTable {
		t.Fatalf("expected return to viewTable after save, got %v", m.mode)
	}
	if ws.updatedServer.Memory != "6G" || ws.updatedServer.MOTD != "Edited Official Server" {
		t.Fatalf("unexpected updated server config: %+v", ws.updatedServer)
	}
}

func TestOfficialUpdatesModalFlow(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	ws.officialUpdates = []OfficialUpdate{
		{
			ServerName:      "vanilla",
			ProfileID:       "vanilla",
			CurrentRevision: "v0.9.0",
			LatestRevision:  "v1.0.0",
			Changes: []ProfileEnvChange{
				{Key: "VERSION", Kind: "changed", CurrentVal: "1.20.4", OfficialVal: "1.21.4"},
			},
		},
	}
	m := resized(sampleModelWith(ws), 120, 30)

	// Deliver workspaceStatusMsg with available official update.
	next, _ := m.Update(workspaceStatusMsg{updates: ws.officialUpdates})
	m = next.(Model)
	if !strings.Contains(plain(m.headerView()), "↑ 1 update(s)") {
		t.Fatalf("expected header update badge, got: %q", plain(m.headerView()))
	}

	// Open updates modal with 'u'.
	next, _ = m.Update(tea.KeyPressMsg{Code: 'u', Text: "u"})
	m = next.(Model)
	if m.mode != viewUpdates {
		t.Fatalf("expected viewUpdates, got %v", m.mode)
	}
	view := plain(m.render())
	if !strings.Contains(view, "VERSION: 1.20.4") || !strings.Contains(view, "1.21.4") {
		t.Fatalf("expected diff rendered in updates modal:\n%s", view)
	}

	// Press enter to backup & apply official update.
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected apply official update command")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if ws.appliedUpdate != "vanilla" {
		t.Fatalf("appliedUpdate = %q, want vanilla", ws.appliedUpdate)
	}
}

func TestResponsiveLayouts(t *testing.T) {
	ws := newFakeWorkspaceService(true)

	// Too-small terminal renders truthful resize notice.
	small := resized(sampleModelWith(ws), 40, 10)
	if out := plain(small.render()); !strings.Contains(out, "Terminal too small") {
		t.Fatalf("expected too-small notice at 40x10, got:\n%s", out)
	}

	for _, sz := range [][2]int{{60, 20}, {80, 24}, {120, 30}} {
		w, h := sz[0], sz[1]
		m := resized(sampleModelWith(ws), w, h)
		m.serveInfo = ws.startServe

		// Main table
		if out := plain(m.render()); !strings.Contains(out, "MC Servers") {
			t.Fatalf("table render at %dx%d missing title", w, h)
		}
		// Empty state with workspace
		empty := resized(sampleModelWith(ws), w, h)
		empty.servers = nil
		if out := plain(empty.render()); !strings.Contains(out, "No servers yet") {
			t.Fatalf("empty state at %dx%d missing actionable prompt", w, h)
		}
		// Catalog modal
		m.mode = viewCatalog
		m.catLoaded = true
		m.catProfiles = ws.catalog
		if out := plain(m.render()); !strings.Contains(out, "Catalog") {
			t.Fatalf("catalog render at %dx%d missing title", w, h)
		}
		// Tools modal
		m.mode = viewTools
		if out := plain(m.render()); !strings.Contains(out, "Workspace & Tools") {
			t.Fatalf("tools render at %dx%d missing title", w, h)
		}
		// Help modal
		m.mode = viewHelp
		if out := plain(m.render()); !strings.Contains(out, "keyboard reference") {
			t.Fatalf("help render at %dx%d missing title", w, h)
		}
	}
}

func TestServeInfoInOutputAfterReopen(t *testing.T) {
	m := resized(sampleModelWith(newFakeWorkspaceService(true)), 160, 40)
	serve := ServeInfo{
		Running:        true,
		PID:            4242,
		URL:            "http://127.0.0.1:3777",
		TunnelProvider: "cloudflare",
		TunnelURL:      "https://long-random-words-for-the-quick-tunnel.trycloudflare.com",
		Token:          "token-0123456789abcdef0123456789abcdef",
		LogFile:        "/tmp/ws/.mcservers/serve.log",
	}
	next, _ := m.Update(workspaceStatusMsg{serve: serve})
	m = next.(Model)

	next, _ = m.Update(tea.KeyPressMsg{Code: 'o', Text: "o"})
	m = next.(Model)
	if m.mode != viewOutput {
		t.Fatalf("expected o to open the output modal, got mode %v", m.mode)
	}
	view := plain(m.render())
	for _, want := range []string{"output · " + serveStatusLabel, serve.URL, serve.TunnelProvider, serve.TunnelURL, serve.Token, serve.LogFile} {
		if !strings.Contains(view, want) {
			t.Fatalf("output modal missing %q:\n%s", want, view)
		}
	}
}

func TestServeInfoKeepsActionOutput(t *testing.T) {
	m := resized(sampleModelWith(newFakeWorkspaceService(true)), 160, 40)
	running := ServeInfo{Running: true, URL: "http://127.0.0.1:3777", Token: "tok"}

	next, _ := m.Update(workspaceStatusMsg{serve: running})
	m = next.(Model)
	next, _ = m.Update(workspaceStatusMsg{})
	m = next.(Model)
	if m.lastOut != "" || m.lastLabel != "" {
		t.Fatalf("expected serve info to leave the output when serve stops, got %q: %q", m.lastLabel, m.lastOut)
	}

	next, _ = m.Update(toolActionDoneMsg{label: "sync catalog", output: "catalog synced"})
	m = next.(Model)
	next, _ = m.Update(workspaceStatusMsg{serve: running})
	m = next.(Model)
	if m.lastLabel != "sync catalog" || m.lastOut != "catalog synced" {
		t.Fatalf("serve info replaced the action output: %q: %q", m.lastLabel, m.lastOut)
	}
}

func TestFormsPrefillSavedTunnelSettings(t *testing.T) {
	ws := newFakeWorkspaceService(true)
	ws.network.TunnelEnabled = true
	ws.network.TunnelProvider = "cloudflare-named"
	ws.network.ServeListen = "0.0.0.0:9090"
	ws.network.CloudflareTunnelToken = "saved-tunnel"
	ws.network.CloudflareDNSEnabled = true
	ws.network.CloudflareDNSAPIToken = "saved-dns"
	ws.network.CloudflareDNSTargetIP = "203.0.113.10"
	m := resized(sampleModelWith(ws), 120, 30)

	next, cmd := m.Update(tea.KeyPressMsg{Code: 'w', Text: "w"})
	m = next.(Model)
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next.(Model)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: '1', Text: "1"})
	m = next.(Model)
	if !m.serveFormOpen {
		t.Fatal("expected serve form open")
	}
	if got := serveTunnelChoices[m.serveTunnelIdx].id; got != "cloudflare-named" {
		t.Fatalf("tunnel choice = %q, want cloudflare-named from workspace.json", got)
	}
	next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected start serve command")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if ws.lastServeOpts.Tunnel != "cloudflare-named" || ws.lastServeOpts.TunnelToken != "saved-tunnel" || ws.lastServeOpts.Listen != "0.0.0.0:9090" {
		t.Fatalf("serve options = %+v, want the saved Named Tunnel token", ws.lastServeOpts)
	}

	m.openNetworkForm()
	if m.netInputs[3].Value() != "saved-dns" || m.netInputs[4].Value() != "203.0.113.10" || !m.netDNSEnabled {
		t.Fatalf("DNS fields = %q %q %t, want the saved settings", m.netInputs[3].Value(), m.netInputs[4].Value(), m.netDNSEnabled)
	}
}

func TestSavedTunnelChoice(t *testing.T) {
	for _, tc := range []struct {
		info NetworkInfo
		want string
	}{
		{NetworkInfo{}, "none"},
		{NetworkInfo{TunnelEnabled: false, TunnelProvider: "cloudflare-named", CloudflareTunnelToken: "t"}, "none"},
		{NetworkInfo{TunnelEnabled: true, TunnelProvider: "tailscale"}, "tailscale"},
		{NetworkInfo{TunnelEnabled: true, TunnelProvider: "cloudflare", CloudflareTunnelToken: "t"}, "cloudflare"},
		{NetworkInfo{TunnelEnabled: true, CloudflareTunnelToken: "t"}, "cloudflare-named"},
	} {
		if got := serveTunnelChoices[savedTunnelChoice(tc.info)].id; got != tc.want {
			t.Fatalf("savedTunnelChoice(%+v) = %q, want %q", tc.info, got, tc.want)
		}
	}
}
