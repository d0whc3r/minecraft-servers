package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
)

// Modals -----------------------------------------------------------------------

// confirmModal overlays a centered confirmation box on the table view.
func (m Model) confirmModal(background string) string {
	c := *m.confirm

	title := "Confirm"
	switch {
	case c.quit:
		title = "Quit"
	case c.deleteServer != "":
		title = "Delete server"
	case c.action == domain.ActionStop:
		title = "Stop server"
	case c.action == domain.ActionRestart:
		title = "Restart server"
	case c.action == domain.ActionBackup:
		title = "Back up server"
	case c.action == domain.ActionStartAll:
		title = "Start all"
	case c.action == domain.ActionStopAll:
		title = "Stop all"
	}

	body := styleModalTitle.Render(title) + "\n\n" + c.question
	if c.impact != "" {
		body += "\n" + styleImpact.Render(c.impact)
	}
	body += "\n\n" + styleChip.Render("y") + " " + styleKeyLabel.Render("confirm") +
		"   " + styleChip.Render("n/esc") + " " + styleKeyLabel.Render("cancel")

	box := styleModalBox.Render(body)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// Help view --------------------------------------------------------------------

func (m Model) helpView() string {
	section := func(title string, rows []string) string {
		head := styleModalTitle.Render(title) + "\n" +
			styleRule.Render(strings.Repeat("─", 34)) + "\n"
		return head + strings.Join(rows, "\n")
	}

	key := func(k, d string) string {
		chip := styleChip.Render(k)
		pad := 10 - lipgloss.Width(chip)
		if pad < 1 {
			pad = 1
		}
		return " " + chip + strings.Repeat(" ", pad) + styleKeyLabel.Render(d)
	}

	colA := section("Navigation", []string{
		key("↑/↓ k/j", "select server"),
		key("g / G", "first / last"),
		key("/ filter", "name · state:run, st:!run, esc clears"),
		key("f", "cycle state: all → up → not up"),
		key("click", "select row · state chips filter"),
		"",
		section("Server actions", []string{
			key("enter", "start · or follow logs"),
			key("s", "start server"),
			key("x", "stop (confirm)"),
			key("r", "restart (confirm)"),
			key("b", "back up server (confirm + info)"),
			key("B", "bulk back up (select list / all)"),
			key("v", "restore backups (single / all)"),
			key("l", "container logs"),
			key("c", "RCON console"),
			key("p", "refresh players"),
			key("e", "edit server config"),
			key("u", "review official profile updates"),
			key("d", "delete stopped server"),
		}),
	})

	wsRows := []string{
		key("S", "start ALL stopped (~RAM shown)"),
		key("X", "stop ALL running"),
		key("o", "last output, or API and tunnel URLs"),
		key("R", "refresh now"),
	}
	if m.ws != nil {
		wsRows = append([]string{
			key("n", "new server from catalog"),
			key("w", "workspace tools (serve/panel/sync/doctor)"),
		}, wsRows...)
	}
	colB := section("Workspace & bulk", wsRows) + "\n" + section("Filtering", []string{
		key("/", "open the filter prompt"),
		key("f", "cycle state: all→up→not up"),
		key("text…", "name substring tokens"),
		key("state:<pfx>", "state prefix (st:, is: too)"),
		key("state:!run", "exclude that state"),
		key("space", "tokens AND together"),
		key("tab / ⇧tab", "complete the state"),
	}) + "\n" + section("App", []string{
		key("?", "toggle this help"),
		key("q", "quit (guarded while busy)"),
		key("esc", "back / clear filter"),
		"",
		styleHeaderDim.Render("auto-refresh 5s · players every 30s"),
	})

	var content string
	if m.width < 84 {
		content = colA + "\n\n" + colB
	} else {
		content = lipgloss.JoinHorizontal(lipgloss.Top, colA, "   ", colB)
	}
	body := styleModalTitle.Render("MC Servers — keyboard reference") + "\n\n" + content

	box := styleModalBox.MaxWidth(max(46, m.width-2)).Render(body)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// Onboarding view (first run / uninitialized workspace) ------------------------

func (m Model) onboardingView() string {
	dir := ""
	if m.ws != nil {
		dir = m.ws.WorkspaceDir()
	}
	modalW := max(44, min(68, m.width-4))
	innerW := modalW - 8

	var lines []string
	lines = append(lines, styleModalTitle.Render("⛏ MC Servers · Workspace Setup"))
	lines = append(lines, "")
	if dir != "" {
		lines = append(lines, styleDetailLabel.Render("Workspace  ")+styleDetailValue.Render(truncate(dir, max(12, innerW-12))))
	}
	lines = append(lines, styleDetailLabel.Render("EULA       ")+styleDetailValue.Render("https://aka.ms/MinecraftEULA"))
	lines = append(lines, "")
	lines = append(lines, "Initialize this workspace and accept the Minecraft EULA to manage")
	lines = append(lines, "official and custom servers interactively.")
	if m.onboardErr != nil {
		lines = append(lines, "", styleToastErr.Render("✗ "+errShort(m.onboardErr)))
	}
	lines = append(lines, "")
	if m.wsBusy != "" {
		lines = append(lines, m.sp.View()+" "+m.wsBusy+"…")
	} else {
		lines = append(lines,
			styleChip.Render("enter / y")+" "+styleSectionTitle.Render("Accept EULA & Initialize")+
				"   "+styleChip.Render("q")+" "+styleKeyLabel.Render("Quit"))
	}

	box := styleModalBox.Width(modalW).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// Catalog / Create server modal ------------------------------------------------

func (m Model) catalogView() string {
	modalW := max(46, min(78, m.width-4))
	innerW := modalW - 8

	if m.catStep == 1 {
		p := m.catSelected
		meta := strings.Join([]string{
			styleBadgeAccent.Render(p.Selector()),
			orDash(p.Type),
			orDash(p.Version),
			orDash(p.Memory),
		}, "  ")

		var lines []string
		lines = append(lines, styleModalTitle.Render("New Server · Configure"))
		lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))
		lines = append(lines, meta)
		lines = append(lines, "")
		lines = append(lines, m.catName.View())
		if m.catErr != nil {
			lines = append(lines, "", styleToastErr.Render("✗ "+errShort(m.catErr)))
		}
		lines = append(lines, "")
		if m.wsBusy != "" {
			lines = append(lines, m.sp.View()+" "+m.wsBusy+"…")
		} else {
			lines = append(lines, renderHints([]hint{
				{"enter", "create & start"},
				{"ctrl+s", "create only"},
				{"esc", "back"},
			}, innerW))
		}
		box := styleModalBox.Width(modalW).Render(strings.Join(lines, "\n"))
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
	}

	vis := m.visibleCatalog()
	rows := m.catalogRows()

	var lines []string
	title := fmt.Sprintf("New Server · Catalog (%d)", len(vis))
	lines = append(lines, styleModalTitle.Render(title))
	lines = append(lines, m.catFilter.View())
	lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))

	switch {
	case !m.catLoaded:
		lines = append(lines, m.sp.View()+" loading profiles…")
	case m.catErr != nil:
		lines = append(lines, styleToastErr.Render("✗ "+errShort(m.catErr)))
	case len(vis) == 0:
		lines = append(lines, styleHeaderDim.Render("  no profiles match"))
	default:
		end := min(len(vis), m.catOffset+rows)
		for i := m.catOffset; i < end; i++ {
			p := vis[i]
			lead := "  "
			if i == m.catCursor {
				lead = "› "
			}
			srcStyle := styleBadgeAccent
			if p.Source == "local" {
				srcStyle = styleToastOk
			}
			var row string
			if innerW < 54 {
				row = fmt.Sprintf("%s%-20s %s", lead, truncate(p.ID, 20), srcStyle.Render(p.Source))
			} else {
				row = fmt.Sprintf("%s%-22s %-8s %-14s %-7s %s",
					lead,
					truncate(p.ID, 22),
					truncate(p.Source, 8),
					truncate(orDash(p.Type), 14),
					truncate(orDash(p.Version), 7),
					truncate(orDash(p.Memory), 5))
			}
			row = fitCell(row, innerW, lipgloss.NewStyle(), false)
			if i == m.catCursor {
				row = styleRowSelected.Render(row)
			}
			lines = append(lines, row)
		}
	}

	lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))
	lines = append(lines, renderHints([]hint{
		{"↑↓", "select"}, {"enter", "choose"}, {"esc", "close"},
	}, innerW))

	box := styleModalBox.Width(modalW).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// Workspace Tools modal --------------------------------------------------------

func (m Model) toolsView() string {
	modalW := max(46, min(78, m.width-4))
	innerW := modalW - 8

	var lines []string
	lines = append(lines, styleModalTitle.Render("Workspace & Tools"))
	lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))

	// Live status summary
	if m.serveInfo.Running {
		lines = append(lines, styleDetailLabel.Render("API (serve) ")+
			styleToastOk.Render("● running")+"  "+
			styleDetailValue.Render(truncate(m.serveInfo.URL, max(16, innerW-24))))
		if m.serveInfo.TunnelProvider != "" {
			tunnelVal := m.serveInfo.TunnelProvider
			if m.serveInfo.TunnelURL != "" {
				tunnelVal += " · " + m.serveInfo.TunnelURL
			}
			lines = append(lines, styleDetailLabel.Render("Tunnel      ")+
				styleDetailValue.Render(truncate(tunnelVal, max(16, innerW-12))))
		}
		if m.serveInfo.Token != "" {
			lines = append(lines, styleDetailLabel.Render("API token   ")+
				styleDetailValue.Render(truncate(m.serveInfo.Token, max(16, innerW-12))))
		}
	} else {
		lines = append(lines, styleDetailLabel.Render("API (serve) ")+styleBadgeMuted.Render("○ stopped"))
	}
	if m.netInfo.RouteDomain != "" {
		lines = append(lines, styleDetailLabel.Render("Network     ")+
			styleDetailValue.Render(truncate(fmt.Sprintf("%s:%d · *.%s", m.netInfo.BindAddress, m.netInfo.Port, m.netInfo.RouteDomain), max(16, innerW-12))))
	}
	if m.panelInfo.Running {
		lines = append(lines, styleDetailLabel.Render("Web panel   ")+styleToastOk.Render("● running"))
	} else {
		lines = append(lines, styleDetailLabel.Render("Web panel   ")+styleBadgeMuted.Render("○ stopped"))
	}
	lines = append(lines, styleRule.Render(strings.Repeat("─", max(10, innerW))))

	switch {
	case m.serveFormOpen:
		lines = append(lines, m.serveFormLines(innerW)...)
	case m.netFormOpen:
		lines = append(lines, m.networkFormLines(innerW)...)
	case m.profFormOpen:
		lines = append(lines, styleSectionTitle.Render("Create local profile (profiles/<name>.env)"))
		lines = append(lines, "")
		for i := range m.profInputs {
			lines = append(lines, m.profInputs[i].View())
		}
		if m.profErr != "" {
			lines = append(lines, "", styleToastErr.Render("✗ "+m.profErr))
		}
		lines = append(lines, "")
		lines = append(lines, renderHints([]hint{
			{"tab", "next field"}, {"enter", "save"}, {"esc", "cancel"},
		}, innerW))
	default:
		items := m.toolItems()
		for i, it := range items {
			lead := "  "
			if i == m.toolCursor {
				lead = "› "
			}
			line := fmt.Sprintf("%s%d. %s", lead, i+1, it.label)
			if innerW >= 58 {
				line = fmt.Sprintf("%s%d. %-30s %s", lead, i+1, truncate(it.label, 30), styleHeaderDim.Render(truncate(it.desc, max(10, innerW-36))))
			}
			line = fitCell(line, innerW, lipgloss.NewStyle(), false)
			if i == m.toolCursor {
				line = styleRowSelected.Render(line)
			}
			lines = append(lines, line)
		}
		lines = append(lines, "")
		if m.wsBusy != "" {
			lines = append(lines, m.sp.View()+" "+m.wsBusy+"…")
		} else {
			if m.toast != "" {
				if m.toastErr {
					lines = append(lines, styleToastErr.Render(truncate(m.toast, innerW)))
				} else {
					lines = append(lines, styleToastOk.Render(truncate(m.toast, innerW)))
				}
			}
			lines = append(lines, renderHints([]hint{
				{"↑↓ / 1-8", "run"}, {"o", "output"}, {"esc", "close"},
			}, innerW))
		}
	}

	box := styleModalBox.Width(modalW).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// Output popup -----------------------------------------------------------------

func (m Model) outputView() string {
	// Wrap instead of clipping, so long paths and URLs stay readable; "/"
	// lets them break between segments.
	innerW := max(20, m.width-4-styleModalBox.GetHorizontalFrameSize())
	lines := strings.Split(ansi.Wrap(m.lastOut, innerW, "/"), "\n")
	maxLines := m.height - 10
	if maxLines < 4 {
		maxLines = 4
	}
	head := ""
	if len(lines) > maxLines {
		head = styleHeaderDim.Render(fmt.Sprintf("… %d earlier lines hidden", len(lines)-maxLines)) + "\n"
		lines = lines[len(lines)-maxLines:]
	}

	status := styleToastOk.Render("✓")
	errBlock := ""
	if m.lastErr != nil {
		status = styleToastErr.Render("✗")
		errLines := strings.Split(ansi.Wrap(strings.TrimSpace(m.lastErr.Error()), innerW, "/"), "\n")
		for i, line := range errLines {
			errLines[i] = styleToastErr.Render(line)
		}
		errBlock = strings.Join(errLines, "\n") + "\n\n"
	}

	body := styleModalTitle.Render("output · "+m.lastLabel) + "  " + status + "\n\n" + errBlock + head +
		strings.Join(lines, "\n") + "\n\n" + styleHeaderDim.Render("press any key to close")

	box := styleModalBox.MaxWidth(m.width - 4).Render(body)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
