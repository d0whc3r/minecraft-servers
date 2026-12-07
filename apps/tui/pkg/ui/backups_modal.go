package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type backupModalKind int

const (
	backupModalSingle backupModalKind = iota
	backupModalBulk
	backupModalRestoreSingle
	backupModalRestoreBulk
)

type backupModalState struct {
	kind        backupModalKind
	server      string // selected server for single-server modes
	step        int    // 0: select targets/archive, 1: confirm with pre-flight info
	loaded      bool
	err         error
	inlineErr   string
	infos       []ServerBackupInfo
	selected    map[string]bool // checked servers for bulk backup / bulk restore
	cursor      int
	stopRunning bool
}

func (m *Model) openBackupSingle(server string) tea.Cmd {
	m.mode = viewBackups
	m.bak = backupModalState{
		kind:     backupModalSingle,
		server:   server,
		step:     1,
		selected: map[string]bool{server: true},
	}
	return loadServerBackupsCmd(m.ws, []string{server})
}

func (m *Model) openBackupBulk() tea.Cmd {
	m.mode = viewBackups
	m.bak = backupModalState{
		kind:     backupModalBulk,
		step:     0,
		selected: make(map[string]bool),
	}
	return loadServerBackupsCmd(m.ws, nil)
}

func (m *Model) openRestoreModal(server string) tea.Cmd {
	m.mode = viewBackups
	kind := backupModalRestoreSingle
	if server == "" {
		kind = backupModalRestoreBulk
	}
	m.bak = backupModalState{
		kind:     kind,
		server:   server,
		step:     0,
		selected: make(map[string]bool),
	}
	return loadServerBackupsCmd(m.ws, nil)
}

func (m *Model) applyLoadedBackups(infos []ServerBackupInfo, err error) {
	m.bak.loaded = true
	m.bak.err = err
	m.bak.inlineErr = ""
	if err != nil {
		return
	}
	m.bak.infos = infos
	m.bak.cursor = 0
	if m.bak.selected == nil {
		m.bak.selected = make(map[string]bool)
	}
	switch m.bak.kind {
	case backupModalBulk:
		for _, info := range infos {
			m.bak.selected[info.Server] = true
		}
	case backupModalRestoreBulk:
		for _, info := range infos {
			if info.BackupCount > 0 {
				m.bak.selected[info.Server] = true
			}
		}
	}
}

func (m Model) serverIsRunning(name string) bool {
	for _, s := range m.servers {
		if s.Name == name {
			return s.Running()
		}
	}
	return false
}

func (m Model) serverStateLabel(name string) string {
	for _, s := range m.servers {
		if s.Name == name {
			return s.StateLabel()
		}
	}
	return "stopped"
}

func (m Model) backupInfoFor(name string) (ServerBackupInfo, bool) {
	for _, info := range m.bak.infos {
		if info.Server == name {
			return info, true
		}
	}
	return ServerBackupInfo{}, false
}

func (m Model) selectedBackupInfos() []ServerBackupInfo {
	var out []ServerBackupInfo
	for _, info := range m.bak.infos {
		if m.bak.selected[info.Server] {
			out = append(out, info)
		}
	}
	return out
}

func (m Model) restorableInfos() []ServerBackupInfo {
	var out []ServerBackupInfo
	for _, info := range m.bak.infos {
		if info.BackupCount > 0 {
			out = append(out, info)
		}
	}
	return out
}

func (m Model) selectedRestoreItems() []RestoreItem {
	switch m.bak.kind {
	case backupModalRestoreSingle:
		info, ok := m.backupInfoFor(m.bak.server)
		if !ok || len(info.Backups) == 0 || m.bak.cursor < 0 || m.bak.cursor >= len(info.Backups) {
			return nil
		}
		return []RestoreItem{{Server: info.Server, File: info.Backups[m.bak.cursor].File}}
	case backupModalRestoreBulk:
		var items []RestoreItem
		for _, info := range m.restorableInfos() {
			if m.bak.selected[info.Server] && len(info.Backups) > 0 {
				items = append(items, RestoreItem{Server: info.Server, File: info.Backups[0].File})
			}
		}
		return items
	}
	return nil
}

func (m Model) handleBackupsKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.wsBusy != "" {
		return m, nil
	}
	key := msg.String()
	if !m.bak.loaded {
		if key == "esc" || key == "q" {
			m.mode = viewTable
		}
		return m, nil
	}

	if m.bak.step == 1 {
		return m.handleBackupsConfirmKey(key)
	}
	return m.handleBackupsSelectKey(key)
}

func (m Model) handleBackupsSelectKey(key string) (tea.Model, tea.Cmd) {
	m.bak.inlineErr = ""

	switch m.bak.kind {
	case backupModalBulk:
		n := len(m.bak.infos)
		switch key {
		case "esc", "q":
			m.mode = viewTable
		case "up", "k":
			if m.bak.cursor > 0 {
				m.bak.cursor--
			}
		case "down", "j":
			if m.bak.cursor < n-1 {
				m.bak.cursor++
			}
		case " ", "space":
			if n > 0 && m.bak.cursor < n {
				name := m.bak.infos[m.bak.cursor].Server
				m.bak.selected[name] = !m.bak.selected[name]
			}
		case "a":
			allSelected := len(m.selectedBackupInfos()) == n && n > 0
			for _, info := range m.bak.infos {
				m.bak.selected[info.Server] = !allSelected
			}
		case "enter":
			if len(m.selectedBackupInfos()) == 0 {
				m.bak.inlineErr = "select at least one server"
				return m, nil
			}
			m.bak.step = 1
		}
		return m, nil

	case backupModalRestoreSingle:
		info, _ := m.backupInfoFor(m.bak.server)
		n := len(info.Backups)
		switch key {
		case "esc", "q":
			m.mode = viewTable
		case "tab":
			m.bak.kind = backupModalRestoreBulk
			m.bak.cursor = 0
			m.bak.selected = make(map[string]bool)
			for _, it := range m.restorableInfos() {
				m.bak.selected[it.Server] = true
			}
		case "up", "k":
			if m.bak.cursor > 0 {
				m.bak.cursor--
			}
		case "down", "j":
			if m.bak.cursor < n-1 {
				m.bak.cursor++
			}
		case "enter":
			if n == 0 {
				m.bak.inlineErr = "no backups available for " + m.bak.server
				return m, nil
			}
			m.bak.step = 1
		}
		return m, nil

	case backupModalRestoreBulk:
		restorable := m.restorableInfos()
		n := len(restorable)
		switch key {
		case "esc", "q":
			m.mode = viewTable
		case "tab":
			if m.bak.server != "" {
				m.bak.kind = backupModalRestoreSingle
				m.bak.cursor = 0
			}
		case "up", "k":
			if m.bak.cursor > 0 {
				m.bak.cursor--
			}
		case "down", "j":
			if m.bak.cursor < n-1 {
				m.bak.cursor++
			}
		case " ", "space":
			if n > 0 && m.bak.cursor < n {
				name := restorable[m.bak.cursor].Server
				m.bak.selected[name] = !m.bak.selected[name]
			}
		case "a":
			selectedCount := len(m.selectedRestoreItems())
			allSelected := selectedCount == n && n > 0
			for _, info := range restorable {
				m.bak.selected[info.Server] = !allSelected
			}
		case "enter":
			if len(m.selectedRestoreItems()) == 0 {
				m.bak.inlineErr = "select at least one server with backups"
				return m, nil
			}
			m.bak.step = 1
		}
		return m, nil
	}
	return m, nil
}

func (m Model) handleBackupsConfirmKey(key string) (tea.Model, tea.Cmd) {
	m.bak.inlineErr = ""
	switch key {
	case "esc", "n", "N":
		if m.bak.kind == backupModalSingle {
			m.mode = viewTable
		} else {
			m.bak.step = 0
		}
		return m, nil
	case "s":
		m.bak.stopRunning = !m.bak.stopRunning
		return m, nil
	case "y", "Y", "enter":
		if m.ws == nil {
			return m, nil
		}
		switch m.bak.kind {
		case backupModalSingle, backupModalBulk:
			infos := m.selectedBackupInfos()
			if len(infos) == 0 {
				m.bak.inlineErr = "no servers selected"
				return m, nil
			}
			names := make([]string, 0, len(infos))
			for _, info := range infos {
				names = append(names, info.Server)
			}
			label := "backup " + names[0]
			if len(names) > 1 {
				label = fmt.Sprintf("backup %d servers", len(names))
			}
			stop := m.bak.stopRunning
			m.wsBusy = label
			return m, toolActionCmd(label, func() (string, error) {
				return m.ws.BackupServers(names, stop)
			})

		case backupModalRestoreSingle, backupModalRestoreBulk:
			items := m.selectedRestoreItems()
			if len(items) == 0 {
				m.bak.inlineErr = "no backups selected"
				return m, nil
			}
			if !m.bak.stopRunning {
				var running []string
				for _, it := range items {
					if m.serverIsRunning(it.Server) {
						running = append(running, it.Server)
					}
				}
				if len(running) > 0 {
					m.bak.inlineErr = fmt.Sprintf("running server(s) (%s): press s to stop & restart, or stop them first", strings.Join(running, ", "))
					return m, nil
				}
			}
			label := "restore " + items[0].Server
			if len(items) > 1 {
				label = fmt.Sprintf("restore %d servers", len(items))
			}
			stop := m.bak.stopRunning
			m.wsBusy = label
			return m, toolActionCmd(label, func() (string, error) {
				return m.ws.RestoreServers(items, stop)
			})
		}
	}
	return m, nil
}

func (m Model) backupsView() string {
	modalW := max(52, min(84, m.width-4))
	innerW := modalW - 8

	var lines []string
	var title string
	switch m.bak.kind {
	case backupModalSingle:
		title = "Backup · " + m.bak.server
	case backupModalBulk:
		title = "Bulk Backup · Select Servers"
		if m.bak.step == 1 {
			title = "Bulk Backup · Confirm"
		}
	case backupModalRestoreSingle:
		title = "Restore · " + m.bak.server
		if m.bak.step == 1 {
			title = "Restore · Confirm (" + m.bak.server + ")"
		}
	case backupModalRestoreBulk:
		title = "Restore · Multi / All Servers (latest)"
		if m.bak.step == 1 {
			title = "Restore · Confirm Multiple"
		}
	}
	lines = append(lines, styleModalTitle.Render(title))
	lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))

	switch {
	case !m.bak.loaded:
		lines = append(lines, m.sp.View()+" inspecting backups and world data…")
	case m.bak.err != nil:
		lines = append(lines, styleToastErr.Render("✗ "+errShort(m.bak.err)))
		lines = append(lines, "", renderHints([]hint{{"esc", "close"}}, innerW))
	case m.wsBusy != "":
		lines = append(lines, m.sp.View()+" "+m.wsBusy+"…")
	case m.bak.step == 1:
		lines = append(lines, m.backupsConfirmLines(innerW)...)
	default:
		lines = append(lines, m.backupsSelectLines(innerW)...)
	}

	box := styleModalBox.Width(modalW).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) backupsSelectLines(innerW int) []string {
	var lines []string
	switch m.bak.kind {
	case backupModalBulk:
		if len(m.bak.infos) == 0 {
			lines = append(lines, styleHeaderDim.Render("  no servers configured in workspace"))
		} else {
			for i, info := range m.bak.infos {
				lead := "  "
				if i == m.bak.cursor {
					lead = "› "
				}
				mark := "[ ]"
				if m.bak.selected[info.Server] {
					mark = "[x]"
				}
				row := fmt.Sprintf("%s%s %-18s %-8s data %-9s %d bak",
					lead, mark, truncate(info.Server, 18), m.serverStateLabel(info.Server), info.DataHuman, info.BackupCount)
				row = fitCell(row, innerW, lipgloss.NewStyle(), false)
				if i == m.bak.cursor {
					row = styleRowSelected.Render(row)
				}
				lines = append(lines, row)
			}
		}
		if m.bak.inlineErr != "" {
			lines = append(lines, "", styleToastErr.Render("✗ "+m.bak.inlineErr))
		}
		lines = append(lines, "", renderHints([]hint{
			{"space", "toggle"}, {"a", "all/none"}, {"enter", "review"}, {"esc", "cancel"},
		}, innerW))

	case backupModalRestoreSingle:
		info, _ := m.backupInfoFor(m.bak.server)
		lines = append(lines, styleDetailLabel.Render("Server  ")+styleDetailValue.Render(
			fmt.Sprintf("%s (%s) · current data: %s", m.bak.server, m.serverStateLabel(m.bak.server), orDash(info.DataHuman))))
		lines = append(lines, "")
		if len(info.Backups) == 0 {
			lines = append(lines, styleHeaderDim.Render("  no backups found for "+m.bak.server))
		} else {
			for i, b := range info.Backups {
				lead := "  "
				if i == m.bak.cursor {
					lead = "› "
				}
				sum := "no sha256"
				if b.HasChecksum {
					sum = "sha256"
				}
				row := fmt.Sprintf("%s%-34s %9s  %s [%s]",
					lead, truncate(b.File, 34), b.SizeHuman, b.Modified.UTC().Format("2006-01-02 15:04"), sum)
				row = fitCell(row, innerW, lipgloss.NewStyle(), false)
				if i == m.bak.cursor {
					row = styleRowSelected.Render(row)
				}
				lines = append(lines, row)
			}
		}
		if m.bak.inlineErr != "" {
			lines = append(lines, "", styleToastErr.Render("✗ "+m.bak.inlineErr))
		}
		lines = append(lines, "", renderHints([]hint{
			{"↑↓", "archive"}, {"tab", "multi/all"}, {"enter", "review"}, {"esc", "cancel"},
		}, innerW))

	case backupModalRestoreBulk:
		restorable := m.restorableInfos()
		if len(restorable) == 0 {
			lines = append(lines, styleHeaderDim.Render("  no servers have backups yet"))
		} else {
			for i, info := range restorable {
				lead := "  "
				if i == m.bak.cursor {
					lead = "› "
				}
				mark := "[ ]"
				if m.bak.selected[info.Server] {
					mark = "[x]"
				}
				latest := info.Backups[0]
				row := fmt.Sprintf("%s%s %-15s %-8s %s (%s)",
					lead, mark, truncate(info.Server, 15), m.serverStateLabel(info.Server), truncate(latest.File, 28), latest.SizeHuman)
				row = fitCell(row, innerW, lipgloss.NewStyle(), false)
				if i == m.bak.cursor {
					row = styleRowSelected.Render(row)
				}
				lines = append(lines, row)
			}
		}
		if m.bak.inlineErr != "" {
			lines = append(lines, "", styleToastErr.Render("✗ "+m.bak.inlineErr))
		}
		hints := []hint{{"space", "toggle"}, {"a", "all/none"}, {"enter", "review"}, {"esc", "cancel"}}
		if m.bak.server != "" {
			hints = append([]hint{{"tab", "single"}}, hints...)
		}
		lines = append(lines, "", renderHints(hints, innerW))
	}
	return lines
}

func (m Model) backupsConfirmLines(innerW int) []string {
	var lines []string
	switch m.bak.kind {
	case backupModalSingle, backupModalBulk:
		infos := m.selectedBackupInfos()
		var totalBytes int64
		var running []string
		lines = append(lines, styleSectionTitle.Render(fmt.Sprintf("Pre-flight summary (%d server(s))", len(infos))))
		for _, info := range infos {
			totalBytes += info.DataBytes
			state := m.serverStateLabel(info.Server)
			if m.serverIsRunning(info.Server) {
				running = append(running, info.Server)
			}
			extra := fmt.Sprintf("%d existing", info.BackupCount)
			if len(info.Backups) > 0 {
				extra += ", latest " + info.Backups[0].SizeHuman
			}
			if n := m.playerCount(info.Server); n > 0 {
				extra += fmt.Sprintf(", %d player(s) online", n)
			}
			lines = append(lines, fmt.Sprintf("  • %s [%s] · data %s · %s", info.Server, state, info.DataHuman, extra))
		}
		lines = append(lines, "")
		lines = append(lines, styleDetailLabel.Render("Total data  ")+styleDetailValue.Render(formatBytesHuman(totalBytes)))
		if len(running) > 0 {
			toggle := "[ ]"
			if m.bak.stopRunning {
				toggle = "[x]"
			}
			lines = append(lines, styleImpact.Render(fmt.Sprintf("⚠ %d server(s) running (%s)", len(running), strings.Join(running, ", "))))
			lines = append(lines, fmt.Sprintf("  %s Stop running server(s) during backup & restart after (press s)", toggle))
		}

	case backupModalRestoreSingle, backupModalRestoreBulk:
		items := m.selectedRestoreItems()
		var running []string
		lines = append(lines, styleSectionTitle.Render(fmt.Sprintf("Restore summary (%d server(s))", len(items))))
		for _, it := range items {
			info, _ := m.backupInfoFor(it.Server)
			state := m.serverStateLabel(it.Server)
			if m.serverIsRunning(it.Server) {
				running = append(running, it.Server)
			}
			var arch BackupArchive
			for _, b := range info.Backups {
				if b.File == it.File {
					arch = b
					break
				}
			}
			sumLabel := "missing .sha256"
			if arch.HasChecksum {
				sumLabel = "sha256 present (verified on restore)"
			}
			lines = append(lines, fmt.Sprintf("  • %s [%s] · current data %s → replaced", it.Server, state, info.DataHuman))
			lines = append(lines, fmt.Sprintf("    Archive: %s (%s, %s) · %s",
				arch.File, arch.SizeHuman, arch.Modified.UTC().Format("2006-01-02 15:04 UTC"), sumLabel))
		}
		lines = append(lines, "")
		lines = append(lines, styleImpact.Render("⚠ WARNING: Replaces all current world data permanently."))
		if len(running) > 0 {
			toggle := "[ ]"
			if m.bak.stopRunning {
				toggle = "[x]"
			}
			lines = append(lines, fmt.Sprintf("  %s Stop running server(s) before restore & restart after (press s)", toggle))
		}
	}

	if m.bak.inlineErr != "" {
		lines = append(lines, "", styleToastErr.Render("✗ "+m.bak.inlineErr))
	}
	lines = append(lines, "")
	hints := []hint{{"y/enter", "confirm"}, {"s", "toggle stop"}, {"n/esc", "back"}}
	lines = append(lines, renderHints(hints, innerW))
	return lines
}

func formatBytesHuman(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit && exp < 3; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGT"[exp])
}
