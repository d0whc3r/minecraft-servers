package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
)

// Keys -----------------------------------------------------------------------

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m.confirmQuitOr()
	}

	if m.confirm != nil {
		return m.handleConfirmKey(msg)
	}

	switch m.mode {
	case viewOnboarding:
		return m.handleOnboardingKey(msg)
	case viewCatalog:
		return m.handleCatalogKey(msg)
	case viewTools:
		return m.handleToolsKey(msg)
	case viewEditServer:
		return m.handleEditServerKey(msg)
	case viewUpdates:
		return m.handleUpdatesKey(msg)
	case viewBackups:
		return m.handleBackupsKey(msg)
	case viewLogs:
		return m.handleLogsKey(msg)
	case viewConsole:
		return m.handleConsoleKey(msg)
	case viewHelp:
		m.mode = viewTable
		return m, nil
	case viewOutput:
		m.mode = viewTable
		return m, nil
	}
	return m.handleTableKey(msg)
}

// confirmQuitOr asks for confirmation when script actions are still running;
// otherwise it quits immediately.
func (m Model) confirmQuitOr() (tea.Model, tea.Cmd) {
	n := m.busyCount()
	if n == 0 {
		m.detachLogs()
		return m, tea.Quit
	}
	m.confirm = &confirmAction{
		question: fmt.Sprintf("%d script action(s) still running. Quit anyway?", n),
		impact:   "Actions already launched keep running outside the TUI.",
		quit:     true,
	}
	return m, nil
}

func (m Model) handleConfirmKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		c := *m.confirm
		m.confirm = nil
		if c.quit {
			m.detachLogs()
			return m, tea.Quit
		}
		if c.deleteServer != "" {
			if m.ws == nil {
				return m, nil
			}
			m.wsBusy = "delete " + c.deleteServer
			return m, deleteServerCmd(m.ws, c.deleteServer)
		}
		return m, m.startAction(c.action, c.server)
	default: // n, esc, anything else cancels
		m.confirm = nil
		return m, nil
	}
}

func (m Model) handleTableKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.filterOpen {
		return m.handleFilterKey(msg)
	}

	srv, ok := m.selected()

	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		m.ensureVisible()
	case "down", "j":
		m.cursor++
		m.clampCursor()
		m.ensureVisible()
	case "g", "home":
		m.cursor = 0
		m.ensureVisible()
	case "G", "end":
		// max guards the empty-filter case: -1 would panic the render loop.
		m.cursor = max(len(m.visible())-1, 0)
		m.ensureVisible()
	case "enter":
		// Contextual primary action: start a stopped server, follow the logs
		// of a running one.
		if !ok {
			break
		}
		if srv.Running() {
			return m, m.attachLogs(srv.Name)
		}
		if m.isBusy(srv.Name) {
			break
		}
		return m, m.startAction(domain.ActionStart, srv.Name)
	case "s":
		if !ok || m.isBusy(srv.Name) {
			break
		}
		if srv.Running() {
			m.setToast(srv.Name+" is already running", false)
			break
		}
		return m, m.startAction(domain.ActionStart, srv.Name)
	case "x":
		if !ok || !srv.Exists() || m.isBusy(srv.Name) {
			break
		}
		c := &confirmAction{action: domain.ActionStop, server: srv.Name,
			question: "Stop " + srv.Name + "?"}
		if n := m.playerCount(srv.Name); n > 0 {
			c.impact = fmt.Sprintf("⚠ %d player(s) online will be disconnected", n)
		}
		m.confirm = c
	case "r":
		if !ok || !srv.Running() || m.isBusy(srv.Name) {
			break
		}
		c := &confirmAction{action: domain.ActionRestart, server: srv.Name,
			question: "Restart " + srv.Name + "?"}
		if n := m.playerCount(srv.Name); n > 0 {
			c.impact = fmt.Sprintf("⚠ %d player(s) online will be kicked", n)
		}
		m.confirm = c
	case "b":
		if !ok || m.isBusy(srv.Name) || m.wsBusy != "" {
			break
		}
		if m.ws != nil {
			return m, m.openBackupSingle(srv.Name)
		}
		c := &confirmAction{
			action:   domain.ActionBackup,
			server:   srv.Name,
			question: "Back up " + srv.Name + "?",
		}
		var parts []string
		if srv.Running() {
			parts = append(parts, "server is running")
			if n := m.playerCount(srv.Name); n > 0 {
				parts = append(parts, fmt.Sprintf("%d player(s) online", n))
			}
		}
		if lbl := m.lastBackupLabel(srv.Name); lbl != "" {
			parts = append(parts, "latest: "+lbl)
		}
		if len(parts) > 0 {
			c.impact = strings.Join(parts, " · ")
		}
		m.confirm = c
	case "B":
		if m.ws == nil {
			m.setToast("bulk backup is available in standalone workspace mode", true)
			break
		}
		if m.wsBusy != "" {
			break
		}
		return m, m.openBackupBulk()
	case "v":
		if m.ws == nil {
			m.setToast("restore is available in standalone workspace mode", true)
			break
		}
		if m.wsBusy != "" {
			break
		}
		target := ""
		if ok {
			target = srv.Name
		}
		return m, m.openRestoreModal(target)
	case "l":
		if !ok || !srv.Running() {
			m.setToast("logs require a running server", true)
			break
		}
		return m, m.attachLogs(srv.Name)
	case "c":
		if !ok || !srv.Running() || !srv.RconEnable {
			m.setToast("RCON console requires a running server with RCON enabled", true)
			break
		}
		m.openConsole(srv.Name)
	case "p":
		if !ok || !srv.Running() || !srv.RconEnable {
			break
		}
		m.playersAt[srv.Name] = time.Now()
		return m, playersCmd(m.svc, srv.Name)
	case "n":
		return m, m.openCatalog()
	case "w":
		return m, m.openTools()
	case "d":
		if m.ws == nil {
			m.setToast("delete is available in standalone workspace mode", true)
			break
		}
		if !ok || m.isBusy(srv.Name) || m.wsBusy != "" {
			break
		}
		if srv.Running() {
			m.setToast("stop "+srv.Name+" before deleting", true)
			break
		}
		m.confirm = &confirmAction{
			deleteServer: srv.Name,
			question:     "Delete " + srv.Name + "?",
			impact:       "Removes config, world data, and backups permanently.",
		}
	case "e":
		if !ok || m.ws == nil || m.wsBusy != "" {
			break
		}
		return m, m.openEditServer(srv.Name)
	case "u":
		if m.ws == nil || m.wsBusy != "" {
			break
		}
		pref := ""
		if ok {
			pref = srv.Name
		}
		return m, m.openUpdatesModal(pref)
	case "S":
		m.confirm = &confirmAction{action: domain.ActionStartAll,
			question: m.startAllQuestion()}
	case "X":
		if m.countRunning() == 0 {
			m.setToast("no servers running", false)
			break
		}
		m.confirm = &confirmAction{action: domain.ActionStopAll,
			question: fmt.Sprintf("Stop all %d running servers?", m.countRunning())}
	case "/":
		m.filterOpen = true
		m.filter.Focus()
		return m, textinput.Blink
	case "f":
		m.cycleStateFilter()
	case "R":
		return m, refreshCmd(m.svc)
	case "o":
		if m.lastOut != "" || m.lastErr != nil {
			m.mode = viewOutput
		}
	case "?":
		m.mode = viewHelp
	case "q":
		return m.confirmQuitOr()
	case "esc":
		if strings.TrimSpace(m.filter.Value()) != "" {
			m.filter.SetValue("")
			m.clampCursor()
		}
	}
	return m, nil
}

func (m Model) handleFilterKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.filterOpen = false
		m.filter.Blur()
	case "esc":
		m.filter.SetValue("")
		m.filterOpen = false
		m.filter.Blur()
		m.clampCursor()
	case "tab":
		m.completeStateToken(1)
	case "shift+tab":
		m.completeStateToken(-1)
	default:
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		m.clampCursor()
		return m, cmd
	}
	m.clampCursor()
	return m, nil
}

func (m Model) handleLogsKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.detachLogs()
		return m, nil
	case "f", "F":
		m.logFollow = !m.logFollow
		if m.logFollow {
			m.logVP.GotoBottom()
		}
		return m, nil
	case "g", "home":
		m.logVP.GotoTop()
		m.logFollow = false
		return m, nil
	case "G", "end":
		m.logVP.GotoBottom()
		m.logFollow = true
		return m, nil
	}
	var cmd tea.Cmd
	m.logVP, cmd = m.logVP.Update(msg)
	// Any scroll that leaves the bottom pauses follow; landing on it resumes.
	m.logFollow = m.logVP.AtBottom()
	return m, cmd
}

func (m Model) handleConsoleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+l":
		m.conLines = nil
		return m, nil
	case "esc":
		if !m.conBusy {
			m.mode = viewTable
		}
		return m, nil
	case "up":
		if m.conPastIx > 0 {
			m.conPastIx--
			m.conInput.SetValue(m.conPast[m.conPastIx])
		}
		return m, nil
	case "down":
		if m.conPastIx < len(m.conPast)-1 {
			m.conPastIx++
			m.conInput.SetValue(m.conPast[m.conPastIx])
		} else {
			m.conPastIx = len(m.conPast)
			m.conInput.SetValue("")
		}
		return m, nil
	case "enter":
		command := strings.TrimSpace(m.conInput.Value())
		if command == "" || m.conBusy {
			return m, nil
		}
		m.conPast = append(m.conPast, command)
		m.conPastIx = len(m.conPast)
		m.appendCon(conEntry{input: command})
		m.conInput.SetValue("")
		m.conBusy = true
		return m, rconCmd(m.svc, m.conServer, command)
	}
	var cmd tea.Cmd
	m.conInput, cmd = m.conInput.Update(msg)
	return m, cmd
}

// Mouse: left click selects the row under the pointer, or toggles a state
// chip of the filter bar (table view only).
func (m Model) handleMouse(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if m.mode != viewTable || m.confirm != nil || m.filterOpen {
		return m, nil
	}
	if msg.Button != tea.MouseLeft {
		return m, nil
	}
	if label, ok := m.filterChipAt(msg.X, msg.Y); ok {
		if strings.TrimSpace(m.filter.Value()) == "state:"+label {
			m.filter.SetValue("") // clicking the active chip clears it
		} else {
			m.filter.SetValue("state:" + label)
		}
		m.clampCursor()
		return m, nil
	}
	row := msg.Y - m.tableTop()
	if row < 0 || row >= len(m.visible()) {
		return m, nil
	}
	m.cursor = row
	m.ensureVisible()
	return m, nil
}

func (m Model) handleOnboardingKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.wsBusy != "" {
		return m, nil
	}
	switch msg.String() {
	case "y", "Y", "enter":
		if m.ws == nil {
			return m, tea.Quit
		}
		m.wsBusy = "initializing workspace"
		m.onboardErr = nil
		return m, initWorkspaceCmd(m.ws)
	case "q", "esc", "n", "N":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) handleCatalogKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.wsBusy != "" {
		return m, nil
	}
	if m.catStep == 1 {
		switch msg.String() {
		case "esc":
			m.catStep = 0
			m.catErr = nil
			m.catName.Blur()
			m.catFilter.Focus()
			return m, textinput.Blink
		case "enter", "ctrl+s":
			name := strings.TrimSpace(m.catName.Value())
			if name == "" {
				m.catErr = fmt.Errorf("server name cannot be empty")
				return m, nil
			}
			startAfter := msg.String() == "enter"
			m.catErr = nil
			m.wsBusy = "create " + name
			return m, createServerCmd(m.ws, name, m.catSelected.Selector(), startAfter)
		default:
			var cmd tea.Cmd
			m.catName, cmd = m.catName.Update(msg)
			return m, cmd
		}
	}

	switch msg.String() {
	case "esc":
		m.mode = viewTable
		m.catFilter.Blur()
		return m, nil
	case "up", "ctrl+p":
		if m.catCursor > 0 {
			m.catCursor--
		}
		m.clampCatalogCursor()
		return m, nil
	case "down", "ctrl+n":
		m.catCursor++
		m.clampCatalogCursor()
		return m, nil
	case "enter":
		vis := m.visibleCatalog()
		if len(vis) == 0 || m.catCursor >= len(vis) {
			return m, nil
		}
		m.catSelected = vis[m.catCursor]
		m.catStep = 1
		m.catErr = nil
		m.catFilter.Blur()
		m.catName.SetValue(m.catSelected.ID)
		m.catName.Focus()
		return m, textinput.Blink
	default:
		var cmd tea.Cmd
		m.catFilter, cmd = m.catFilter.Update(msg)
		m.catCursor = 0
		m.catOffset = 0
		m.clampCatalogCursor()
		return m, cmd
	}
}

func (m Model) handleToolsKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.wsBusy != "" {
		return m, nil
	}
	if m.profFormOpen {
		return m.handleProfileFormKey(msg)
	}
	if m.serveFormOpen {
		return m.handleServeFormKey(msg)
	}
	if m.netFormOpen {
		return m.handleNetworkFormKey(msg)
	}

	items := m.toolItems()
	switch msg.String() {
	case "esc", "q":
		m.mode = viewTable
		return m, nil
	case "up", "k":
		if m.toolCursor > 0 {
			m.toolCursor--
		}
		return m, nil
	case "down", "j":
		if m.toolCursor < len(items)-1 {
			m.toolCursor++
		}
		return m, nil
	case "o":
		if m.lastOut != "" || m.lastErr != nil {
			m.mode = viewOutput
		}
		return m, nil
	case "enter":
		if m.toolCursor >= 0 && m.toolCursor < len(items) {
			return m.runToolItem(items[m.toolCursor].id)
		}
	case "1", "2", "3", "4", "5", "6", "7", "8":
		idx := int(msg.String()[0] - '1')
		if idx >= 0 && idx < len(items) {
			m.toolCursor = idx
			return m.runToolItem(items[idx].id)
		}
	}
	return m, nil
}

func (m Model) runToolItem(id string) (tea.Model, tea.Cmd) {
	if m.ws == nil {
		return m, nil
	}
	switch id {
	case "serve":
		if m.serveInfo.Running {
			m.wsBusy = "stop serve"
			return m, toolActionCmd("stop serve", m.ws.StopServe)
		}
		return m, m.openServeForm()
	case "network":
		return m, m.openNetworkForm()
	case "panel":
		if m.panelInfo.Running {
			m.wsBusy = "stop panel"
			return m, toolActionCmd("stop panel", m.ws.StopPanel)
		}
		m.wsBusy = "start panel"
		return m, toolActionCmd("start panel", m.ws.StartPanel)
	case "catalog":
		return m, m.openCatalog()
	case "sync":
		m.wsBusy = "sync catalog"
		return m, toolActionCmd("sync catalog", m.ws.SyncCatalog)
	case "updates":
		return m, m.openUpdatesModal("")
	case "profile":
		return m, m.openProfileForm()
	case "doctor":
		m.wsBusy = "doctor"
		return m, toolActionCmd("doctor", m.ws.Doctor)
	}
	return m, nil
}

func (m Model) handleProfileFormKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.profFormOpen = false
		m.profErr = ""
		for i := range m.profInputs {
			m.profInputs[i].Blur()
		}
		return m, nil
	case "tab", "down":
		m.profInputs[m.profFocus].Blur()
		m.profFocus = (m.profFocus + 1) % len(m.profInputs)
		m.profInputs[m.profFocus].Focus()
		return m, textinput.Blink
	case "shift+tab", "up":
		m.profInputs[m.profFocus].Blur()
		m.profFocus = (m.profFocus + len(m.profInputs) - 1) % len(m.profInputs)
		m.profInputs[m.profFocus].Focus()
		return m, textinput.Blink
	case "enter", "ctrl+s":
		if msg.String() == "enter" && m.profFocus < len(m.profInputs)-1 {
			m.profInputs[m.profFocus].Blur()
			m.profFocus++
			m.profInputs[m.profFocus].Focus()
			return m, textinput.Blink
		}
		name := strings.TrimSpace(m.profInputs[0].Value())
		sType := strings.TrimSpace(m.profInputs[1].Value())
		mcVer := strings.TrimSpace(m.profInputs[2].Value())
		mem := strings.TrimSpace(m.profInputs[3].Value())
		if name == "" || sType == "" || mcVer == "" || mem == "" {
			m.profErr = "all fields (name, type, version, memory) are required"
			return m, nil
		}
		m.profFormOpen = false
		m.profErr = ""
		for i := range m.profInputs {
			m.profInputs[i].Blur()
		}
		m.wsBusy = "create profile " + name
		return m, toolActionCmd("create profile "+name, func() (string, error) {
			return m.ws.CreateLocalProfile(name, sType, mcVer, mem)
		})
	default:
		var cmd tea.Cmd
		m.profInputs[m.profFocus], cmd = m.profInputs[m.profFocus].Update(msg)
		return m, cmd
	}
}
