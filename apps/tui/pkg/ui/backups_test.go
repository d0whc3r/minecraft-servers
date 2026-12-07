package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func sampleBackupInfos() []ServerBackupInfo {
	ts := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	return []ServerBackupInfo{
		{
			Server:      "rlcraft",
			DataBytes:   5 * 1024 * 1024,
			DataHuman:   "5.0 MiB",
			BackupCount: 2,
			Backups: []BackupArchive{
				{File: "rlcraft-20261207-100000.tar.gz", SizeBytes: 2 * 1024 * 1024, SizeHuman: "2.0 MiB", Modified: ts, HasChecksum: true},
				{File: "rlcraft-20261206-100000.tar.gz", SizeBytes: 1800 * 1024, SizeHuman: "1.8 MiB", Modified: ts.Add(-24 * time.Hour), HasChecksum: false},
			},
		},
		{
			Server:      "vanilla",
			DataBytes:   12 * 1024 * 1024,
			DataHuman:   "12.0 MiB",
			BackupCount: 1,
			Backups: []BackupArchive{
				{File: "vanilla-20261207-090000.tar.gz", SizeBytes: 4 * 1024 * 1024, SizeHuman: "4.0 MiB", Modified: ts.Add(-time.Hour), HasChecksum: true},
			},
		},
		{
			Server:      "atm10",
			DataBytes:   2048,
			DataHuman:   "2.0 KiB",
			BackupCount: 0,
		},
	}
}

func sendBackupMsg(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func backupKey(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	default:
		r := []rune(s)[0]
		return tea.KeyPressMsg{Code: r, Text: s}
	}
}

func setupBackupsTestModel(t *testing.T) (Model, *fakeWorkspaceService) {
	t.Helper()
	ws := newFakeWorkspaceService(true)
	ws.backupInfos = sampleBackupInfos()
	m := resized(New(ws), 110, 34)
	m = sendBackupMsg(m, serversMsg{servers: sampleServers()})
	return m, ws
}

func TestBackupSingleWithConfirmAndPreFlightInfo(t *testing.T) {
	m, ws := setupBackupsTestModel(t)

	// Cursor 0 is rlcraft (running). Press b -> opens single backup confirm modal.
	next, cmd := m.Update(backupKey("b"))
	m = next.(Model)
	if m.mode != viewBackups || cmd == nil {
		t.Fatalf("expected viewBackups with load cmd, got mode=%v cmd=%v", m.mode, cmd)
	}
	m = sendBackupMsg(m, cmd())

	rendered := m.render()
	for _, want := range []string{"Backup · rlcraft", "5.0 MiB", "2 existing", "running"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected %q in single backup confirm view:\n%s", want, rendered)
		}
	}

	// Cancel with n -> returns to table without calling BackupServers.
	m = sendBackupMsg(m, backupKey("n"))
	if m.mode != viewTable || len(ws.backedUpServers) != 0 {
		t.Fatalf("expected table mode with no backup after cancel, got mode=%v servers=%v", m.mode, ws.backedUpServers)
	}

	// Open again, toggle stop-and-restart with s, confirm with y.
	next, cmd = m.Update(backupKey("b"))
	m = next.(Model)
	m = sendBackupMsg(m, cmd())
	m = sendBackupMsg(m, backupKey("s"))
	next, cmd = m.Update(backupKey("y"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected backup execution cmd on confirm")
	}
	m = sendBackupMsg(m, cmd())

	if !slices.Equal(ws.backedUpServers, []string{"rlcraft"}) || !ws.backedUpStop {
		t.Fatalf("expected BackupServers([rlcraft], stop=true), got servers=%v stop=%v", ws.backedUpServers, ws.backedUpStop)
	}
	if m.mode != viewTable {
		t.Fatalf("expected return to viewTable after backup, got %v", m.mode)
	}
}

func TestBackupBulkSelectListAndAll(t *testing.T) {
	m, ws := setupBackupsTestModel(t)

	next, cmd := m.Update(backupKey("B"))
	m = next.(Model)
	if m.mode != viewBackups || cmd == nil {
		t.Fatalf("expected viewBackups for B, got mode=%v", m.mode)
	}
	m = sendBackupMsg(m, cmd())

	// Toggle all off with 'a', try enter -> inline error.
	m = sendBackupMsg(m, backupKey("a"))
	m = sendBackupMsg(m, backupKey("enter"))
	if !strings.Contains(m.render(), "select at least one server") {
		t.Fatalf("expected inline error when no servers selected:\n%s", m.render())
	}

	// Select first (rlcraft) and third (atm10) via space/down.
	m = sendBackupMsg(m, backupKey("space"))
	m = sendBackupMsg(m, backupKey("down"))
	m = sendBackupMsg(m, backupKey("down"))
	m = sendBackupMsg(m, backupKey("space"))

	// Review pre-flight confirmation.
	m = sendBackupMsg(m, backupKey("enter"))
	rendered := m.render()
	if !strings.Contains(rendered, "Pre-flight summary (2 server(s))") || !strings.Contains(rendered, "rlcraft") || !strings.Contains(rendered, "atm10") {
		t.Fatalf("unexpected bulk backup confirm view:\n%s", rendered)
	}

	next, cmd = m.Update(backupKey("y"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected bulk backup cmd on confirm")
	}
	m = sendBackupMsg(m, cmd())

	if !slices.Equal(ws.backedUpServers, []string{"rlcraft", "atm10"}) {
		t.Fatalf("expected [rlcraft atm10], got %v", ws.backedUpServers)
	}
}

func TestRestoreSingleAndBulkWithConfirmAndRunningGuard(t *testing.T) {
	m, ws := setupBackupsTestModel(t)

	// Cursor 0 is rlcraft (running). Press v -> restore modal for rlcraft.
	next, cmd := m.Update(backupKey("v"))
	m = next.(Model)
	if m.mode != viewBackups || cmd == nil {
		t.Fatalf("expected viewBackups for v, got mode=%v", m.mode)
	}
	m = sendBackupMsg(m, cmd())

	// Select second archive (down), proceed to confirm (enter).
	m = sendBackupMsg(m, backupKey("down"))
	m = sendBackupMsg(m, backupKey("enter"))
	rendered := m.render()
	if !strings.Contains(rendered, "rlcraft-20261206-100000.tar.gz") || !strings.Contains(rendered, "Replaces all current world data permanently") {
		t.Fatalf("unexpected restore confirm view:\n%s", rendered)
	}

	// Confirming while rlcraft is running without stopRunning must block with inline error.
	m = sendBackupMsg(m, backupKey("y"))
	if !strings.Contains(m.render(), "press s to stop & restart") || len(ws.restoredItems) != 0 {
		t.Fatalf("expected running server guard, got restored=%v\n%s", ws.restoredItems, m.render())
	}

	// Enable stopRunning with s and confirm with y.
	m = sendBackupMsg(m, backupKey("s"))
	next, cmd = m.Update(backupKey("y"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected restore cmd after enabling stopRunning")
	}
	m = sendBackupMsg(m, cmd())

	if len(ws.restoredItems) != 1 || ws.restoredItems[0].Server != "rlcraft" || ws.restoredItems[0].File != "rlcraft-20261206-100000.tar.gz" || !ws.restoredStop {
		t.Fatalf("unexpected restored items: %+v stop=%v", ws.restoredItems, ws.restoredStop)
	}

	// Now test bulk/all restore via tab.
	ws.restoredItems = nil
	ws.restoredStop = false
	next, cmd = m.Update(backupKey("v"))
	m = next.(Model)
	m = sendBackupMsg(m, cmd())
	m = sendBackupMsg(m, backupKey("tab")) // switch to multi/all restore (rlcraft + vanilla have backups)
	m = sendBackupMsg(m, backupKey("enter"))
	m = sendBackupMsg(m, backupKey("s")) // stop running rlcraft
	next, cmd = m.Update(backupKey("y"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected bulk restore cmd")
	}
	m = sendBackupMsg(m, cmd())

	if len(ws.restoredItems) != 2 || ws.restoredItems[0].Server != "rlcraft" || ws.restoredItems[1].Server != "vanilla" {
		t.Fatalf("expected bulk restore for rlcraft and vanilla, got %+v", ws.restoredItems)
	}
}
