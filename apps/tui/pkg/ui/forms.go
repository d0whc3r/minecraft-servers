package ui

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type tunnelChoice struct {
	id    string
	label string
	desc  string
}

var serveTunnelChoices = []tunnelChoice{
	{id: "none", label: "Local / LAN only", desc: "No HTTPS tunnel (use listen address directly)"},
	{id: "cloudflare", label: "Cloudflare Quick Tunnel", desc: "Ephemeral https://*.trycloudflare.com (requires cloudflared)"},
	{id: "cloudflare-named", label: "Cloudflare Named Tunnel", desc: "Persistent custom domain via --tunnel-token (requires cloudflared)"},
	{id: "tailscale", label: "Tailscale Serve", desc: "Private HTTPS https://*.ts.net on your tailnet (requires tailscale)"},
}

// Serve & Tunnel form ---------------------------------------------------------

func newServeInputs() [2]textinput.Model {
	listen := textinput.New()
	listen.Prompt = "Listen: "
	listen.Placeholder = "127.0.0.1:8080"
	listen.CharLimit = 80

	token := textinput.New()
	token.Prompt = "Token:  "
	token.Placeholder = "token, or the whole cloudflared tunnel run --token … command"
	token.EchoMode = textinput.EchoPassword
	token.CharLimit = 512

	return [2]textinput.Model{listen, token}
}

func (m *Model) openServeForm() tea.Cmd {
	m.serveFormOpen = true
	m.profFormOpen = false
	m.netFormOpen = false
	m.serveErr = ""
	m.serveFocus = 0 // 0: tunnel selector, 1: listen, 2: token
	if m.serveTunnelIdx <= 0 || m.serveTunnelIdx >= len(serveTunnelChoices) {
		m.serveTunnelIdx = savedTunnelChoice(m.netInfo)
	}
	if strings.TrimSpace(m.serveInputs[0].Value()) == "" {
		m.serveInputs[0].SetValue(cmp.Or(m.netInfo.ServeListen, "127.0.0.1:8080"))
	}
	if strings.TrimSpace(m.serveInputs[1].Value()) == "" {
		m.serveInputs[1].SetValue(m.netInfo.CloudflareTunnelToken)
	}
	m.serveInputs[0].Blur()
	m.serveInputs[1].Blur()
	return nil
}

// savedTunnelChoice returns the index in serveTunnelChoices of the tunnel saved
// in workspace.json. A disabled tunnel is "none", and with no saved provider a
// token means a Named Tunnel.
func savedTunnelChoice(info NetworkInfo) int {
	if !info.TunnelEnabled {
		return 0
	}
	id := info.TunnelProvider
	if id == "" && info.CloudflareTunnelToken != "" {
		id = "cloudflare-named"
	}
	for i, choice := range serveTunnelChoices {
		if choice.id == id {
			return i
		}
	}
	return 0
}

func (m Model) serveMaxFocus() int {
	if serveTunnelChoices[m.serveTunnelIdx].id == "cloudflare-named" {
		return 2
	}
	return 1
}

func (m *Model) syncServeFocus() tea.Cmd {
	m.serveInputs[0].Blur()
	m.serveInputs[1].Blur()
	if m.serveFocus == 1 {
		m.serveInputs[0].Focus()
		return textinput.Blink
	}
	if m.serveFocus == 2 {
		m.serveInputs[1].Focus()
		return textinput.Blink
	}
	return nil
}

func (m Model) handleServeFormKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	maxFocus := m.serveMaxFocus()
	switch msg.String() {
	case "esc":
		m.serveFormOpen = false
		m.serveErr = ""
		m.serveInputs[0].Blur()
		m.serveInputs[1].Blur()
		return m, nil
	case "tab", "down":
		m.serveFocus = (m.serveFocus + 1) % (maxFocus + 1)
		return m, m.syncServeFocus()
	case "shift+tab", "up":
		m.serveFocus = (m.serveFocus + maxFocus) % (maxFocus + 1)
		return m, m.syncServeFocus()
	case "left", "h":
		if m.serveFocus == 0 {
			m.serveTunnelIdx = (m.serveTunnelIdx + len(serveTunnelChoices) - 1) % len(serveTunnelChoices)
			m.serveErr = ""
			return m, nil
		}
	case "right", "l", " ":
		if m.serveFocus == 0 {
			m.serveTunnelIdx = (m.serveTunnelIdx + 1) % len(serveTunnelChoices)
			m.serveErr = ""
			return m, nil
		}
	case "enter", "ctrl+s":
		choice := serveTunnelChoices[m.serveTunnelIdx]
		listen := strings.TrimSpace(m.serveInputs[0].Value())
		if listen == "" {
			listen = "127.0.0.1:8080"
		}
		tok := strings.TrimSpace(m.serveInputs[1].Value())
		if choice.id == "cloudflare-named" && tok == "" {
			m.serveErr = "Cloudflare Named Tunnel requires a token (paste it once: it is saved in workspace.json)"
			m.serveFocus = 2
			return m, m.syncServeFocus()
		}
		m.serveFormOpen = false
		m.serveErr = ""
		m.serveInputs[0].Blur()
		m.serveInputs[1].Blur()
		m.wsBusy = "start serve"
		return m, startServeCmd(m.ws, ServeOptions{
			Listen:      listen,
			Tunnel:      choice.id,
			TunnelToken: tok,
		})
	}

	if m.serveFocus == 1 {
		var cmd tea.Cmd
		m.serveInputs[0], cmd = m.serveInputs[0].Update(msg)
		return m, cmd
	}
	if m.serveFocus == 2 {
		var cmd tea.Cmd
		m.serveInputs[1], cmd = m.serveInputs[1].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) serveFormLines(innerW int) []string {
	choice := serveTunnelChoices[m.serveTunnelIdx]
	var lines []string
	lines = append(lines, styleSectionTitle.Render("Start Management API (serve) · Tunnel"))
	lines = append(lines, "")

	modeLabel := fmt.Sprintf("Tunnel: ◀ %s ▶  (%d/%d)", choice.label, m.serveTunnelIdx+1, len(serveTunnelChoices))
	if m.serveFocus == 0 {
		lines = append(lines, styleRowSelected.Render(fitCell(modeLabel, innerW, lipgloss.NewStyle(), false)))
	} else {
		lines = append(lines, styleDetailValue.Render(modeLabel))
	}
	lines = append(lines, styleHeaderDim.Render("  "+truncate(choice.desc, max(12, innerW-2))))
	lines = append(lines, "")
	lines = append(lines, m.serveInputs[0].View())
	if choice.id == "cloudflare-named" {
		lines = append(lines, m.serveInputs[1].View())
	}
	if m.serveErr != "" {
		lines = append(lines, "", styleToastErr.Render("✗ "+m.serveErr))
	}
	lines = append(lines, "")
	lines = append(lines, renderHints([]hint{
		{"←/→", "tunnel"}, {"tab", "field"}, {"enter", "start"}, {"esc", "cancel"},
	}, innerW))
	return lines
}

// Network, nip.io & Cloudflare DNS form ---------------------------------------

func newNetworkInputs() [5]textinput.Model {
	specs := [5]struct {
		prompt      string
		placeholder string
		limit       int
		secret      bool
	}{
		{"Bind IP:      ", "127.0.0.1 or 0.0.0.0", 64, false},
		{"Port:         ", "25565", 6, false},
		{"Route domain: ", "localhost | <lan-ip>.nip.io | mc.example.com", 128, false},
		{"CF DNS token: ", "optional Cloudflare API token (Zone:DNS:Edit)", 256, true},
		{"CF Target IP: ", "optional IPv4 (blank = auto public IP)", 64, false},
	}
	var inputs [5]textinput.Model
	for i, sp := range specs {
		ti := textinput.New()
		ti.Prompt = sp.prompt
		ti.Placeholder = sp.placeholder
		ti.CharLimit = sp.limit
		if sp.secret {
			ti.EchoMode = textinput.EchoPassword
		}
		inputs[i] = ti
	}
	return inputs
}

func (m *Model) openNetworkForm() tea.Cmd {
	m.netFormOpen = true
	m.profFormOpen = false
	m.serveFormOpen = false
	m.netErr = ""
	m.netFocus = 0
	m.netLANIdx = 0

	bind := m.netInfo.BindAddress
	if bind == "" {
		bind = "127.0.0.1"
	}
	port := m.netInfo.Port
	if port == 0 {
		port = 25565
	}
	domain := m.netInfo.RouteDomain
	if domain == "" {
		domain = "localhost"
	}
	m.netInputs[0].SetValue(bind)
	m.netInputs[1].SetValue(strconv.Itoa(port))
	m.netInputs[2].SetValue(domain)
	if strings.TrimSpace(m.netInputs[3].Value()) == "" {
		m.netInputs[3].SetValue(m.netInfo.CloudflareDNSAPIToken)
	}
	if strings.TrimSpace(m.netInputs[4].Value()) == "" {
		m.netInputs[4].SetValue(m.netInfo.CloudflareDNSTargetIP)
	}
	m.netDNSEnabled = m.netInfo.CloudflareDNSEnabled
	for i := range m.netInputs {
		m.netInputs[i].Blur()
	}
	m.netInputs[0].Focus()
	return textinput.Blink
}

func (m Model) handleNetworkFormKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.netFormOpen = false
		m.netErr = ""
		for i := range m.netInputs {
			m.netInputs[i].Blur()
		}
		return m, nil
	case "f1", "alt+l":
		m.netInputs[0].SetValue("127.0.0.1")
		m.netInputs[2].SetValue("localhost")
		m.netErr = ""
		return m, nil
	case "f2", "alt+n":
		if len(m.netInfo.LANIPs) == 0 {
			m.netErr = "no non-loopback LAN IPv4 address detected on this host"
			return m, nil
		}
		ip := m.netInfo.LANIPs[m.netLANIdx%len(m.netInfo.LANIPs)]
		m.netLANIdx = (m.netLANIdx + 1) % len(m.netInfo.LANIPs)
		m.netInputs[0].SetValue("0.0.0.0")
		m.netInputs[2].SetValue(ip + ".nip.io")
		m.netErr = ""
		return m, nil
	case "f3", "alt+d":
		m.netInputs[0].SetValue("0.0.0.0")
		if strings.TrimSpace(m.netInputs[2].Value()) == "localhost" || strings.HasSuffix(strings.TrimSpace(m.netInputs[2].Value()), ".nip.io") {
			m.netInputs[2].SetValue("")
		}
		m.netInputs[m.netFocus].Blur()
		m.netFocus = 2
		m.netInputs[2].Focus()
		m.netErr = ""
		return m, textinput.Blink
	case "f4", "alt+c":
		m.netDNSEnabled = !m.netDNSEnabled
		m.netErr = ""
		return m, nil
	case "tab", "down":
		m.netInputs[m.netFocus].Blur()
		m.netFocus = (m.netFocus + 1) % len(m.netInputs)
		m.netInputs[m.netFocus].Focus()
		return m, textinput.Blink
	case "shift+tab", "up":
		m.netInputs[m.netFocus].Blur()
		m.netFocus = (m.netFocus + len(m.netInputs) - 1) % len(m.netInputs)
		m.netInputs[m.netFocus].Focus()
		return m, textinput.Blink
	case "enter", "ctrl+s":
		bind := strings.TrimSpace(m.netInputs[0].Value())
		portStr := strings.TrimSpace(m.netInputs[1].Value())
		domain := strings.ToLower(strings.TrimSpace(m.netInputs[2].Value()))
		cfToken := strings.TrimSpace(m.netInputs[3].Value())
		cfIP := strings.TrimSpace(m.netInputs[4].Value())

		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			m.netErr = "port must be between 1 and 65535"
			return m, nil
		}
		if bind == "" || domain == "" {
			m.netErr = "bind IP and route domain are required"
			return m, nil
		}
		dnsEnabled := m.netDNSEnabled
		if dnsEnabled && cfToken == "" {
			m.netErr = "Cloudflare DNS sync is on: enter the API token, or press F4 to turn it off"
			return m, nil
		}

		m.netFormOpen = false
		m.netErr = ""
		for i := range m.netInputs {
			m.netInputs[i].Blur()
		}
		m.wsBusy = "update network"
		return m, toolActionCmd("update network", func() (string, error) {
			out, err := m.ws.UpdateNetwork(bind, port, domain)
			if err != nil {
				return "", err
			}
			if err := m.ws.SaveCloudflareDNS(dnsEnabled, cfToken, cfIP); err != nil {
				return out, fmt.Errorf("network saved, but saving the Cloudflare DNS settings failed: %w", err)
			}
			if dnsEnabled {
				cfOut, cfErr := m.ws.SyncCloudflareDNS(cfToken, domain, cfIP, port)
				if cfErr != nil {
					return out, fmt.Errorf("network saved, but Cloudflare DNS sync failed: %w", cfErr)
				}
				out += "\n" + cfOut
			}
			return out, nil
		})
	default:
		var cmd tea.Cmd
		m.netInputs[m.netFocus], cmd = m.netInputs[m.netFocus].Update(msg)
		return m, cmd
	}
}

func (m Model) networkFormLines(innerW int) []string {
	var lines []string
	lines = append(lines, styleSectionTitle.Render("Network & Routing (workspace.json + Cloudflare DNS)"))
	if len(m.netInfo.LANIPs) > 0 {
		lines = append(lines, styleHeaderDim.Render("Detected LAN IPv4: "+strings.Join(m.netInfo.LANIPs, ", ")))
	}
	lines = append(lines, styleHeaderDim.Render("Presets: F1/Alt+L localhost · F2/Alt+N LAN nip.io · F3/Alt+D custom domain"))
	lines = append(lines, "")
	for i := range m.netInputs {
		lines = append(lines, m.netInputs[i].View())
	}
	if m.netDNSEnabled {
		lines = append(lines, "CF DNS sync:  ON  · syncs on save (F4/Alt+C turns it off)")
	} else {
		lines = append(lines, styleHeaderDim.Render("CF DNS sync:  OFF · token and IP stay saved (F4/Alt+C turns it on)"))
	}
	domain := strings.TrimSpace(m.netInputs[2].Value())
	if domain != "" && domain != "localhost" && !strings.HasSuffix(domain, ".nip.io") {
		lines = append(lines, styleHeaderDim.Render("Cloudflare: creates DNS-only (grey cloud) A *."+domain+" + SRV if port != 25565"))
	}
	if m.netErr != "" {
		lines = append(lines, "", styleToastErr.Render("✗ "+m.netErr))
	}
	lines = append(lines, "")
	lines = append(lines, renderHints([]hint{
		{"tab", "field"}, {"F2", "LAN nip.io"}, {"F4", "CF DNS on/off"}, {"enter", "save"}, {"esc", "cancel"},
	}, innerW))
	return lines
}

// Edit configured server modal (official or custom) ---------------------------

func newEditServerInputs() [7]textinput.Model {
	specs := [7]struct {
		prompt      string
		placeholder string
		limit       int
	}{
		{"Memory:      ", "4G, 8G, 12G", 16},
		{"Version:     ", "1.21.4", 32},
		{"Max players: ", "20", 8},
		{"Difficulty:  ", "peaceful | easy | normal | hard", 16},
		{"MOTD:        ", "Server description", 160},
		{"Online mode: ", "true | false", 8},
		{"Extra env:   ", "optional KEY=VALUE (e.g. VIEW_DISTANCE=12)", 200},
	}
	var inputs [7]textinput.Model
	for i, sp := range specs {
		ti := textinput.New()
		ti.Prompt = sp.prompt
		ti.Placeholder = sp.placeholder
		ti.CharLimit = sp.limit
		inputs[i] = ti
	}
	return inputs
}

func (m *Model) openEditServer(name string) tea.Cmd {
	if m.ws == nil {
		m.setToast("server editing is available in standalone workspace mode", true)
		return nil
	}
	m.mode = viewEditServer
	m.editLoaded = false
	m.editErr = ""
	m.editFocus = 0
	m.editServer = ServerConfig{Name: name}
	for i := range m.editInputs {
		m.editInputs[i].SetValue("")
		m.editInputs[i].Blur()
	}
	return loadServerConfigCmd(m.ws, name)
}

func (m *Model) applyLoadedServerConfig(cfg ServerConfig) tea.Cmd {
	m.editLoaded = true
	m.editServer = cfg
	m.editInputs[0].SetValue(cfg.Memory)
	m.editInputs[1].SetValue(cfg.Version)
	m.editInputs[2].SetValue(cfg.MaxPlayers)
	m.editInputs[3].SetValue(cfg.Difficulty)
	m.editInputs[4].SetValue(cfg.MOTD)
	m.editInputs[5].SetValue(cfg.OnlineMode)
	m.editInputs[6].SetValue("")
	m.editFocus = 0
	for i := range m.editInputs {
		m.editInputs[i].Blur()
	}
	m.editInputs[0].Focus()
	return textinput.Blink
}

func (m Model) handleEditServerKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.wsBusy != "" {
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.mode = viewTable
		m.editErr = ""
		for i := range m.editInputs {
			m.editInputs[i].Blur()
		}
		return m, nil
	}
	if !m.editLoaded {
		return m, nil
	}
	switch msg.String() {
	case "tab", "down":
		m.editInputs[m.editFocus].Blur()
		m.editFocus = (m.editFocus + 1) % len(m.editInputs)
		m.editInputs[m.editFocus].Focus()
		return m, textinput.Blink
	case "shift+tab", "up":
		m.editInputs[m.editFocus].Blur()
		m.editFocus = (m.editFocus + len(m.editInputs) - 1) % len(m.editInputs)
		m.editInputs[m.editFocus].Focus()
		return m, textinput.Blink
	case "enter", "ctrl+s":
		cfg := m.editServer
		cfg.Memory = strings.TrimSpace(m.editInputs[0].Value())
		cfg.Version = strings.TrimSpace(m.editInputs[1].Value())
		cfg.MaxPlayers = strings.TrimSpace(m.editInputs[2].Value())
		cfg.Difficulty = strings.TrimSpace(m.editInputs[3].Value())
		cfg.MOTD = strings.TrimSpace(m.editInputs[4].Value())
		cfg.OnlineMode = strings.TrimSpace(m.editInputs[5].Value())
		cfg.ExtraEnv = strings.TrimSpace(m.editInputs[6].Value())
		if cfg.Memory == "" || cfg.Version == "" {
			m.editErr = "memory and version cannot be empty"
			return m, nil
		}
		m.editErr = ""
		for i := range m.editInputs {
			m.editInputs[i].Blur()
		}
		m.wsBusy = "save " + cfg.Name
		return m, toolActionCmd("edit "+cfg.Name, func() (string, error) {
			return m.ws.UpdateServerConfig(cfg)
		})
	default:
		var cmd tea.Cmd
		m.editInputs[m.editFocus], cmd = m.editInputs[m.editFocus].Update(msg)
		return m, cmd
	}
}

func (m Model) editServerView() string {
	modalW := max(48, min(78, m.width-4))
	innerW := modalW - 8

	var lines []string
	title := "Edit Server · " + m.editServer.Name
	lines = append(lines, styleModalTitle.Render(title))
	lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))

	if !m.editLoaded && m.editErr == "" {
		lines = append(lines, m.sp.View()+" loading profile.env…")
	} else {
		source := m.editServer.Source
		if source == "" {
			source = "custom"
		}
		lines = append(lines, styleBadgeAccent.Render(source)+"  "+styleDetailValue.Render(orDash(m.editServer.Type)))
		lines = append(lines, "")
		for i := range m.editInputs {
			lines = append(lines, m.editInputs[i].View())
		}
		if m.editErr != "" {
			lines = append(lines, "", styleToastErr.Render("✗ "+m.editErr))
		}
		lines = append(lines, "")
		if m.wsBusy != "" {
			lines = append(lines, m.sp.View()+" "+m.wsBusy+"…")
		} else {
			lines = append(lines, renderHints([]hint{
				{"tab", "field"}, {"enter/ctrl+s", "save"}, {"esc", "cancel"},
			}, innerW))
		}
	}

	box := styleModalBox.Width(modalW).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// Official profile updates & diff modal ---------------------------------------

func (m Model) findUpdateForServer(name string) (OfficialUpdate, bool) {
	for _, u := range m.officialUpdates {
		if u.ServerName == name {
			return u, true
		}
	}
	return OfficialUpdate{}, false
}

func (m *Model) openUpdatesModal(preferredServer string) tea.Cmd {
	if m.ws == nil {
		m.setToast("official profile updates are available in standalone workspace mode", true)
		return nil
	}
	m.mode = viewUpdates
	m.updatesCursor = 0
	for i, u := range m.officialUpdates {
		if u.ServerName == preferredServer {
			m.updatesCursor = i
			break
		}
	}
	return workspaceStatusCmd(m.ws)
}

func (m Model) handleUpdatesKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.wsBusy != "" {
		return m, nil
	}
	switch msg.String() {
	case "esc", "q", "k":
		m.mode = viewTable
		return m, nil
	case "up":
		if m.updatesCursor > 0 {
			m.updatesCursor--
		}
		return m, nil
	case "down", "j":
		if m.updatesCursor < len(m.officialUpdates)-1 {
			m.updatesCursor++
		}
		return m, nil
	case "enter", "u":
		if len(m.officialUpdates) == 0 || m.updatesCursor >= len(m.officialUpdates) {
			return m, nil
		}
		u := m.officialUpdates[m.updatesCursor]
		m.wsBusy = "update " + u.ServerName
		return m, toolActionCmd("apply official "+u.ServerName, func() (string, error) {
			return m.ws.ApplyOfficialUpdate(u.ServerName)
		})
	}
	return m, nil
}

func (m Model) updatesView() string {
	modalW := max(52, min(84, m.width-4))
	innerW := modalW - 8

	var lines []string
	lines = append(lines, styleModalTitle.Render(fmt.Sprintf("Official Profile Updates (%d)", len(m.officialUpdates))))
	lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))

	if len(m.officialUpdates) == 0 {
		lines = append(lines, styleToastOk.Render("✓ All official servers match the latest official catalog."))
		lines = append(lines, "")
		lines = append(lines, renderHints([]hint{{"esc", "close"}}, innerW))
	} else {
		if m.updatesCursor >= len(m.officialUpdates) {
			m.updatesCursor = len(m.officialUpdates) - 1
		}
		for i, u := range m.officialUpdates {
			lead := "  "
			if i == m.updatesCursor {
				lead = "› "
			}
			row := fmt.Sprintf("%s%-20s official:%-18s (%d diff)", lead, truncate(u.ServerName, 20), truncate(u.ProfileID, 18), len(u.Changes))
			row = fitCell(row, innerW, lipgloss.NewStyle(), false)
			if i == m.updatesCursor {
				row = styleRowSelected.Render(row)
			}
			lines = append(lines, row)
		}

		sel := m.officialUpdates[m.updatesCursor]
		lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))
		lines = append(lines, styleSectionTitle.Render(fmt.Sprintf("Diff for %s (%s → %s)", sel.ServerName, orDash(sel.CurrentRevision), orDash(sel.LatestRevision))))

		maxDiff := max(4, min(10, m.height-16))
		for i, ch := range sel.Changes {
			if i >= maxDiff {
				lines = append(lines, styleHeaderDim.Render(fmt.Sprintf("  … and %d more change(s)", len(sel.Changes)-maxDiff)))
				break
			}
			switch ch.Kind {
			case "added":
				lines = append(lines, styleToastOk.Render(truncate(fmt.Sprintf("  + %s=%s", ch.Key, ch.OfficialVal), innerW)))
			case "removed":
				lines = append(lines, styleToastErr.Render(truncate(fmt.Sprintf("  - %s=%s", ch.Key, ch.CurrentVal), innerW)))
			default:
				lines = append(lines, styleBadgeAccent.Render(truncate(fmt.Sprintf("  ~ %s: %s → %s", ch.Key, ch.CurrentVal, ch.OfficialVal), innerW)))
			}
		}

		lines = append(lines, "")
		lines = append(lines, styleHeaderDim.Render("Applying backs up profile.env (+ world data if present) before updating."))
		if m.wsBusy != "" {
			lines = append(lines, m.sp.View()+" "+m.wsBusy+"…")
		} else {
			lines = append(lines, renderHints([]hint{
				{"↑↓", "select"}, {"enter/u", "backup & apply"}, {"k/esc", "keep mine"},
			}, innerW))
		}
	}

	box := styleModalBox.Width(modalW).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
