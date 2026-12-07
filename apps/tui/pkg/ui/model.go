// Package ui is the presentation layer: a Bubble Tea model that renders the
// dashboard and translates keystrokes into app.Service operations.
package ui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/backups"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
)

type viewMode int

const (
	viewTable viewMode = iota
	viewLogs
	viewConsole
	viewHelp
	viewOutput
	viewOnboarding
	viewCatalog
	viewTools
	viewEditServer
	viewUpdates
	viewBackups
)

// confirmAction is a pending destructive action awaiting user confirmation.
// quit marks the special "actions still running" exit guard; deleteServer
// marks a permanent workspace server deletion.
type confirmAction struct {
	action       domain.Action
	server       string // "" for global actions
	deleteServer string // non-empty for workspace server deletion
	question     string
	impact       string // optional second line: who/what is affected
	quit         bool
}

// busyAction tracks a running script action and when it started, so the UI
// can show "start vanilla… 12s" live.
type busyAction struct {
	action  domain.Action
	started time.Time
}

// event is one line of the activity feed (toasts + history).
type event struct {
	at    time.Time
	text  string
	isErr bool
}

// conEntry is one RCON exchange: the echoed command and its reply.
type conEntry struct {
	input string
	reply string
	isErr bool
}

const (
	maxLogLines  = 3000
	maxLogRune   = 1000
	maxConEntrys = 200
	maxEvents    = 50

	filterMaxWidth = 46 // visible length of the filter placeholder

	playersTTL   = 30 * time.Second // don't re-poll a server before this
	playersEvery = 6                // …and only check on every Nth refresh tick
)

// Model implements tea.Model for the server dashboard.
type Model struct {
	svc Service
	ws  WorkspaceService // nil in repo/kubernetes modes

	width  int
	height int

	servers []domain.Server
	loadErr error
	loaded  bool
	cursor  int
	offset  int // first visible table row

	mode viewMode

	filter     textinput.Model
	filterOpen bool

	sp        spinner.Model
	busy      map[string]busyAction // server name -> running action
	globalAct *busyAction           // nil, or start-all / stop-all
	wsBusy    string                // non-empty while a workspace tool/create/delete runs
	toast     string
	toastErr  bool
	events    []event // newest last, capped
	lastOut   string
	lastLabel string
	lastErr   error // full error of the last action, shown in the output modal

	confirm *confirmAction

	// onboarding view (uninitialized workspace)
	onboardErr error

	// catalog / create modal
	catProfiles []CatalogProfile
	catLoaded   bool
	catErr      error
	catFilter   textinput.Model
	catCursor   int
	catOffset   int
	catStep     int // 0: pick profile, 1: edit server name & create/start
	catSelected CatalogProfile
	catName     textinput.Model

	// workspace tools modal
	serveInfo      ServeInfo
	panelInfo      PanelInfo
	netInfo        NetworkInfo
	toolCursor     int
	profFormOpen   bool
	profFocus      int
	profInputs     [4]textinput.Model // name, type, version, memory
	profErr        string
	serveFormOpen  bool
	serveTunnelIdx int
	serveFocus     int
	serveInputs    [2]textinput.Model // listen, tunnel token
	serveErr       string
	netFormOpen    bool
	netFocus       int
	netLANIdx      int
	netInputs      [5]textinput.Model // bind, port, domain, cf token, cf ip
	netDNSEnabled  bool               // Cloudflare DNS sync switch of the network form
	netErr         string

	// edit configured server modal
	editServer ServerConfig
	editLoaded bool
	editFocus  int
	editInputs [7]textinput.Model
	editErr    string

	// official profile updates modal
	officialUpdates []OfficialUpdate
	updatesCursor   int

	// backup & restore modal
	bak backupModalState

	// logs view
	logVP        viewport.Model
	logLines     []string
	logServer    string
	logCancel    context.CancelFunc
	logCh        chan dockerLogLine
	logFollow    bool
	logErr       string
	logStartedAt time.Time

	// console view
	conServer string
	conInput  textinput.Model
	conLines  []conEntry
	conPast   []string
	conPastIx int
	conBusy   bool

	// players (RCON "list"), keyed by server with fetch timestamps
	players   map[string]string
	playersAt map[string]time.Time
	ticks     int

	// newest backup per server, refreshed with each snapshot so View never
	// touches the filesystem (it renders many times per second).
	latestBackups map[string]backups.Backup

	refreshedAt time.Time
}

// New builds the dashboard model for a repository service.
func New(svc Service) Model {
	filter := textinput.New()
	filter.Placeholder = "<name> · state:<pfx> · !negate · tab completes"
	filter.Prompt = "/"
	filter.CharLimit = 100

	conInput := textinput.New()
	conInput.Placeholder = "rcon command (try: list, help)"
	conInput.Prompt = "❯ "
	conInput.CharLimit = 200

	catFilter := textinput.New()
	catFilter.Placeholder = "search official or local profiles…"
	catFilter.Prompt = "/ "
	catFilter.CharLimit = 80

	catName := textinput.New()
	catName.Placeholder = "lowercase hostname (e.g. survival)"
	catName.Prompt = "Name: "
	catName.CharLimit = 63

	profPlaceholders := [4]string{"my-paper", "PAPER", "1.21.4", "4G"}
	profPrompts := [4]string{"Name:    ", "Type:    ", "Version: ", "Memory:  "}
	var profInputs [4]textinput.Model
	for i := range profInputs {
		ti := textinput.New()
		ti.Placeholder = profPlaceholders[i]
		ti.Prompt = profPrompts[i]
		ti.CharLimit = 64
		profInputs[i] = ti
	}

	sp := spinner.New(spinner.WithSpinner(spinner.MiniDot))

	ws, _ := svc.(WorkspaceService)
	mode := viewTable
	if ws != nil && !ws.Initialized() {
		mode = viewOnboarding
	}

	return Model{
		svc:           svc,
		ws:            ws,
		mode:          mode,
		sp:            sp,
		busy:          make(map[string]busyAction),
		filter:        filter,
		conInput:      conInput,
		catFilter:     catFilter,
		catName:       catName,
		profInputs:    profInputs,
		serveInputs:   newServeInputs(),
		netInputs:     newNetworkInputs(),
		editInputs:    newEditServerInputs(),
		players:       make(map[string]string),
		playersAt:     make(map[string]time.Time),
		latestBackups: make(map[string]backups.Backup),
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	if m.mode == viewOnboarding {
		return m.sp.Tick
	}
	cmds := []tea.Cmd{m.sp.Tick, refreshCmd(m.svc), tickCmd()}
	if m.ws != nil {
		cmds = append(cmds, workspaceStatusCmd(m.ws))
	}
	return tea.Batch(cmds...)
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		// v2 textinputs clip their placeholder to Width, so give the filter
		// room for its grammar hint while leaving the census chips visible.
		m.filter.SetWidth(max(20, min(filterMaxWidth, msg.Width-70)))
		m.conInput.SetWidth(max(20, msg.Width-4))
		modalInputW := max(20, min(52, msg.Width-16))
		m.catFilter.SetWidth(modalInputW)
		m.catName.SetWidth(modalInputW)
		for i := range m.profInputs {
			m.profInputs[i].SetWidth(max(16, modalInputW-10))
		}
		for i := range m.serveInputs {
			m.serveInputs[i].SetWidth(max(16, modalInputW-10))
		}
		for i := range m.netInputs {
			m.netInputs[i].SetWidth(max(16, modalInputW-14))
		}
		for i := range m.editInputs {
			m.editInputs[i].SetWidth(max(16, modalInputW-14))
		}
		m.logVP.SetWidth(msg.Width - 2)
		m.logVP.SetHeight(msg.Height - 4)
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.sp, cmd = m.sp.Update(msg)
		return m, cmd

	case tickMsg:
		if m.mode == viewOnboarding {
			return m, tickCmd()
		}
		m.ticks++
		cmds := []tea.Cmd{refreshCmd(m.svc), tickCmd()}
		if m.ws != nil && m.ticks%2 == 0 {
			cmds = append(cmds, workspaceStatusCmd(m.ws))
		}
		if cmd := m.maybeFetchPlayers(); cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case initWorkspaceDoneMsg:
		m.wsBusy = ""
		if msg.err != nil {
			m.onboardErr = msg.err
			return m, nil
		}
		m.onboardErr = nil
		m.mode = viewTable
		m.setToast("✓ workspace initialized — press n to start an official server", false)
		return m, tea.Batch(refreshCmd(m.svc), tickCmd(), workspaceStatusCmd(m.ws))

	case catalogLoadedMsg:
		m.catLoaded = true
		m.catErr = msg.err
		if msg.err == nil {
			m.catProfiles = msg.profiles
		}
		m.clampCatalogCursor()
		return m, nil

	case createServerDoneMsg:
		m.wsBusy = ""
		m.lastLabel = "create " + msg.name
		m.lastOut = msg.output
		m.lastErr = msg.err
		if msg.err != nil {
			m.catErr = msg.err
			m.setToast("✗ create "+msg.name+" · "+errShort(msg.err), true)
			return m, nil
		}
		m.catErr = nil
		m.mode = viewTable
		m.catStep = 0
		m.catName.Blur()
		m.catFilter.Blur()
		if msg.startAfter {
			m.setToast("✓ created "+msg.name+" — starting…", false)
			return m, tea.Batch(refreshCmd(m.svc), m.startAction(domain.ActionStart, msg.name))
		}
		m.setToast("✓ created "+msg.name, false)
		return m, refreshCmd(m.svc)

	case deleteServerDoneMsg:
		m.wsBusy = ""
		m.lastLabel = "delete " + msg.name
		m.lastOut = msg.output
		m.lastErr = msg.err
		if msg.err != nil {
			m.setToast("✗ delete "+msg.name+" · "+errShort(msg.err), true)
			return m, nil
		}
		m.setToast("✓ deleted "+msg.name, false)
		return m, refreshCmd(m.svc)

	case workspaceStatusMsg:
		if msg.serveErr == nil {
			m.serveInfo = msg.serve
			m.showServeInOutput()
		}
		if msg.panelErr == nil {
			m.panelInfo = msg.panel
		}
		if msg.netErr == nil {
			m.netInfo = msg.network
		}
		if msg.updatesErr == nil {
			m.officialUpdates = msg.updates
			if m.updatesCursor >= len(m.officialUpdates) {
				m.updatesCursor = max(0, len(m.officialUpdates)-1)
			}
		}
		return m, nil

	case serverConfigLoadedMsg:
		if msg.err != nil {
			m.editErr = errShort(msg.err)
			return m, nil
		}
		return m, m.applyLoadedServerConfig(msg.cfg)

	case serverBackupsLoadedMsg:
		m.applyLoadedBackups(msg.infos, msg.err)
		return m, nil

	case toolActionDoneMsg:
		m.wsBusy = ""
		m.lastLabel = msg.label
		m.lastOut = msg.output
		m.lastErr = msg.err
		if msg.err != nil {
			if m.mode == viewEditServer {
				m.editErr = errShort(msg.err)
			}
			if m.mode == viewBackups {
				m.bak.inlineErr = errShort(msg.err)
			}
			m.setToast("✗ "+msg.label+" · "+errShort(msg.err), true)
			return m, nil
		}
		if msg.serve != nil {
			m.serveInfo = *msg.serve
		}
		if m.mode == viewEditServer || m.mode == viewBackups {
			m.mode = viewTable
		}
		m.setToast("✓ "+msg.label, false)
		cmds := []tea.Cmd{workspaceStatusCmd(m.ws)}
		if msg.label == "sync catalog" || strings.HasPrefix(msg.label, "create profile") {
			m.catLoaded = false
		}
		if msg.label == "update network" || strings.HasPrefix(msg.label, "edit ") || strings.HasPrefix(msg.label, "apply official ") || strings.HasPrefix(msg.label, "backup ") || strings.HasPrefix(msg.label, "restore ") {
			cmds = append(cmds, refreshCmd(m.svc))
		}
		return m, tea.Batch(cmds...)

	case serversMsg:
		m.loaded = true
		m.loadErr = msg.err
		if msg.err == nil {
			m.servers = msg.servers
			m.refreshedAt = time.Now()
			m.refreshBackups()
		}
		m.clampCursor()
		return m, nil

	case actionDoneMsg:
		return m.handleActionDone(msg)

	case rconDoneMsg:
		m.conBusy = false
		reply := msg.output
		if msg.err != nil {
			reply = strings.TrimSpace(reply)
			if reply == "" {
				reply = msg.err.Error()
			}
		}
		m.appendCon(conEntry{reply: reply, isErr: msg.err != nil})
		return m, nil

	case playersMsg:
		m.playersAt[msg.server] = time.Now()
		if msg.err != nil {
			m.players[msg.server] = ""
			return m, nil
		}
		m.players[msg.server] = msg.output
		return m, nil

	case logStartedMsg:
		if m.mode == viewLogs && msg.server == m.logServer {
			m.logFollow = true
			m.logStartedAt = time.Now()
			m.syncLogViewport()
		}
		return m, nil

	case logLineMsg:
		if msg.ch != m.logCh {
			return m, nil // stale: the stream was detached or re-attached
		}
		if msg.line.Err != nil {
			m.logErr = "error: " + msg.line.Err.Error()
		}
		m.appendLogLine(msg.line.Text)
		m.syncLogViewport()
		return m, waitLogLineCmd(m.logCh)

	case logClosedMsg:
		if msg.ch == m.logCh && m.mode == viewLogs {
			m.logErr = "log stream ended (press esc)"
		}
		return m, nil

	case tea.MouseWheelMsg:
		if m.mode != viewLogs || m.logCh == nil {
			return m, nil
		}
		var cmd tea.Cmd
		m.logVP, cmd = m.logVP.Update(msg)
		m.logFollow = m.logVP.AtBottom()
		return m, cmd

	case tea.MouseClickMsg:
		return m.handleMouse(msg)

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// View implements tea.Model. The dashboard owns the alternate screen and
// requests cell-motion mouse events (row selection, filter chips).
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) handleActionDone(msg actionDoneMsg) (tea.Model, tea.Cmd) {
	elapsed := time.Duration(0)
	if msg.server != "" {
		if ba, ok := m.busy[msg.server]; ok {
			elapsed = time.Since(ba.started)
			delete(m.busy, msg.server)
		}
	} else if m.globalAct != nil && m.globalAct.action == msg.action {
		elapsed = time.Since(m.globalAct.started)
		m.globalAct = nil
	}

	verb := msg.action.Verb(msg.server)
	m.lastLabel = verb
	m.lastOut = msg.output
	m.lastErr = msg.err

	if msg.err != nil {
		m.setToast("✗ "+verb+" · "+errShort(msg.err), true)
	} else {
		m.setToast("✓ "+verb+" · "+formatDuration(elapsed), false)
	}
	return m, refreshCmd(m.svc)
}

// setToast updates the status-line toast and the activity feed at once.
func (m *Model) setToast(text string, isErr bool) {
	m.toast = text
	m.toastErr = isErr
	m.addEvent(text, isErr)
}

// addEvent appends to the activity feed, dropping the oldest entries.
func (m *Model) addEvent(text string, isErr bool) {
	m.events = append(m.events, event{at: time.Now(), text: text, isErr: isErr})
	if len(m.events) > maxEvents {
		m.events = m.events[len(m.events)-maxEvents:]
	}
}

func errShort(err error) string {
	s := err.Error()
	if i := strings.Index(s, "\n"); i > 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 120 {
		s = string(r[:117]) + "…"
	}
	return s
}

// maybeFetchPlayers polls the selected running server's player count when the
// cached value is stale, throttled to every playersEvery-th refresh tick.
func (m *Model) maybeFetchPlayers() tea.Cmd {
	if m.ticks%playersEvery != 0 {
		return nil
	}
	s, ok := m.selected()
	if !ok || !s.Running() || !s.RconEnable {
		return nil
	}
	if time.Since(m.playersAt[s.Name]) < playersTTL {
		return nil
	}
	m.playersAt[s.Name] = time.Now() // guard against duplicate in-flight polls
	return playersCmd(m.svc, s.Name)
}

// startAllQuestion builds the confirmation text, including the approximate RAM
// footprint of the servers that would be started.
func (m Model) startAllQuestion() string {
	stopped := 0
	ramGB := 0
	for _, s := range m.servers {
		if !s.Running() {
			stopped++
			ramGB += domain.MemoryGB(s.Memory)
		}
	}
	q := fmt.Sprintf("Start all %d stopped servers?", stopped)
	if ramGB > 0 {
		q += fmt.Sprintf(" (~%dG RAM total)", ramGB)
	}
	return q
}

// memoryInUse sums the configured memory of every running server.
func (m Model) memoryInUse() int {
	total := 0
	for _, s := range m.servers {
		if s.Running() {
			total += domain.MemoryGB(s.Memory)
		}
	}
	return total
}

// playerCount returns the online player count for a server (0 when unknown).
func (m Model) playerCount(server string) int {
	counts, ok := domain.ParsePlayers(m.players[server])
	if !ok {
		return 0
	}
	return counts.Online
}

// Selection & filtering -------------------------------------------------------

// visible applies the filter line to the server rows. The value is a set of
// whitespace-separated tokens that must all match: plain tokens are name
// substrings, and `state:<prefix>` tokens (aliases st:, is:) prefix-match the
// state label — a leading ! negates, e.g. state:!run hides running servers.
func (m Model) visible() []domain.Server {
	query := strings.TrimSpace(m.filter.Value())
	if query == "" {
		return m.servers
	}
	tokens := strings.Fields(strings.ToLower(query))
	out := make([]domain.Server, 0, len(m.servers))
	for _, s := range m.servers {
		if serverMatches(s, tokens) {
			out = append(out, s)
		}
	}
	return out
}

func serverMatches(s domain.Server, tokens []string) bool {
	for _, tok := range tokens {
		if _, prefix, negate, ok := stateToken(tok); ok {
			if s.MatchesStatePrefix(prefix) == negate {
				return false
			}
			continue
		}
		if !strings.Contains(strings.ToLower(s.Name), tok) {
			return false
		}
	}
	return true
}

// stateToken recognizes a state token, returning its alias spelling plus the
// optional ! negation. A bare "state:" (no prefix) matches every server.
func stateToken(tok string) (key, prefix string, negate, ok bool) {
	for _, key := range []string{"state:", "st:", "is:"} {
		rest, found := strings.CutPrefix(tok, key)
		if !found {
			continue
		}
		if negate = strings.HasPrefix(rest, "!"); negate {
			rest = strings.TrimPrefix(rest, "!")
		}
		return key, rest, negate, true
	}
	return "", "", false, false
}

// stateLabels is the state vocabulary in cycle order: what tab completes and
// what the vocabulary line census counts.
var stateLabels = []string{"running", "restarting", "paused", "created", "exited", "dead", "absent"}

// completeStateToken replaces the trailing empty or state token with the next
// state label in cycle order (previous with a negative step), keeping the
// typed alias and ! negation. Plain name tokens are never touched, so
// completion can't corrupt a name query; a trailing space starts a new one.
func (m *Model) completeStateToken(step int) {
	value := m.filter.Value()
	trailingSpace := strings.HasSuffix(value, " ")
	fields := strings.Fields(value)

	var head, tok string
	switch {
	case trailingSpace:
		head = strings.TrimRight(value, " ")
	case len(fields) > 0:
		head, tok = strings.Join(fields[:len(fields)-1], " "), fields[len(fields)-1]
	}

	key, prefix, negate := "state:", "", false
	if tok != "" {
		k, p, n, ok := stateToken(strings.ToLower(tok))
		if !ok {
			return
		}
		key, prefix, negate = k, p, n
	}

	candidates := make([]string, 0, len(stateLabels))
	for _, label := range stateLabels {
		if strings.HasPrefix(label, prefix) {
			candidates = append(candidates, label)
		}
	}
	if len(candidates) == 0 {
		candidates = stateLabels // unknown prefix: offer the full vocabulary
	}
	if len(candidates) == 1 && candidates[0] == prefix {
		candidates = stateLabels // already complete: keep cycling the menu
	}

	cur := -1
	if step < 0 {
		cur = 0 // first shift+tab wraps in from the end
	}
	for i, c := range candidates {
		if c == prefix {
			cur = i
		}
	}
	next := candidates[(cur+step+len(candidates))%len(candidates)]

	completed := head
	if completed != "" {
		completed += " "
	}
	bang := ""
	if negate {
		bang = "!"
	}
	m.filter.SetValue(completed + key + bang + next)
	m.clampCursor()
}

// cycleStateFilter rotates the quick state filter: all → running → everything
// else → all. It drives the shared filter input, so the prompt render, the
// n/n counter and esc-to-clear keep a single source of truth.
func (m *Model) cycleStateFilter() {
	switch strings.TrimSpace(m.filter.Value()) {
	case "state:running":
		m.filter.SetValue("state:!running")
	case "state:!running":
		m.filter.SetValue("")
	default:
		m.filter.SetValue("state:running")
	}
	m.clampCursor()
}

func (m Model) selected() (domain.Server, bool) {
	vis := m.visible()
	if m.cursor < 0 || m.cursor >= len(vis) {
		return domain.Server{}, false
	}
	return vis[m.cursor], true
}

func (m *Model) clampCursor() {
	if n := len(m.visible()); m.cursor >= n {
		m.cursor = n - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) ensureVisible() {
	rows := m.tableRows()
	if rows <= 0 {
		m.offset = 0
		return
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
}

func (m *Model) countRunning() int {
	n := 0
	for _, s := range m.servers {
		if s.Running() {
			n++
		}
	}
	return n
}

// Action plumbing -------------------------------------------------------------

func (m *Model) startAction(action domain.Action, server string) tea.Cmd {
	if server != "" {
		if m.isBusy(server) {
			return nil
		}
		m.busy[server] = busyAction{action: action, started: time.Now()}
	} else {
		if m.globalAct != nil {
			return nil
		}
		m.globalAct = &busyAction{action: action, started: time.Now()}
	}
	return runActionCmd(m.svc, action, server)
}

func (m *Model) isBusy(server string) bool {
	if m.globalAct != nil {
		return true
	}
	_, busy := m.busy[server]
	return busy
}

func (m *Model) busyCount() int {
	n := len(m.busy)
	if m.globalAct != nil {
		n++
	}
	if m.wsBusy != "" {
		n++
	}
	return n
}

// Catalog & workspace helpers -------------------------------------------------

func (m *Model) openCatalog() tea.Cmd {
	if m.ws == nil {
		m.setToast("catalog is available in standalone workspace mode", true)
		return nil
	}
	m.mode = viewCatalog
	m.catStep = 0
	m.catErr = nil
	m.catFilter.SetValue("")
	m.catFilter.Focus()
	m.catName.Blur()
	m.catCursor = 0
	m.catOffset = 0
	if !m.catLoaded {
		return tea.Batch(textinput.Blink, loadCatalogCmd(m.ws))
	}
	return textinput.Blink
}

func (m Model) visibleCatalog() []CatalogProfile {
	q := strings.ToLower(strings.TrimSpace(m.catFilter.Value()))
	if q == "" {
		return m.catProfiles
	}
	tokens := strings.Fields(q)
	out := make([]CatalogProfile, 0, len(m.catProfiles))
	for _, p := range m.catProfiles {
		hay := strings.ToLower(p.Source + ":" + p.ID + " " + p.Type + " " + p.Version + " " + p.Memory)
		matched := true
		for _, tok := range tokens {
			if !strings.Contains(hay, tok) {
				matched = false
				break
			}
		}
		if matched {
			out = append(out, p)
		}
	}
	return out
}

func (m *Model) clampCatalogCursor() {
	vis := m.visibleCatalog()
	if m.catCursor >= len(vis) {
		m.catCursor = len(vis) - 1
	}
	if m.catCursor < 0 {
		m.catCursor = 0
	}
	rows := m.catalogRows()
	if m.catCursor < m.catOffset {
		m.catOffset = m.catCursor
	}
	if m.catCursor >= m.catOffset+rows {
		m.catOffset = m.catCursor - rows + 1
	}
	if m.catOffset < 0 {
		m.catOffset = 0
	}
}

func (m Model) catalogRows() int {
	r := m.height - 14
	if r < 4 {
		r = 4
	}
	if r > 12 {
		r = 12
	}
	return r
}

func (m *Model) openTools() tea.Cmd {
	if m.ws == nil {
		m.setToast("workspace tools are available in standalone workspace mode", true)
		return nil
	}
	m.mode = viewTools
	m.profFormOpen = false
	m.profErr = ""
	m.serveFormOpen = false
	m.serveErr = ""
	m.netFormOpen = false
	m.netErr = ""
	if m.toolCursor < 0 || m.toolCursor >= len(m.toolItems()) {
		m.toolCursor = 0
	}
	return workspaceStatusCmd(m.ws)
}

func (m *Model) openProfileForm() tea.Cmd {
	m.profFormOpen = true
	m.profErr = ""
	m.profFocus = 0
	defaults := [4]string{"", "PAPER", "1.21.4", "4G"}
	for i := range m.profInputs {
		m.profInputs[i].SetValue(defaults[i])
		m.profInputs[i].Blur()
	}
	m.profInputs[0].Focus()
	return textinput.Blink
}

type toolItem struct {
	id    string
	label string
	desc  string
}

func (m Model) toolItems() []toolItem {
	serveLabel := "Start background API (serve)"
	serveDesc := "Run HTTP API in background for the web panel"
	if m.serveInfo.Running {
		serveLabel = "Stop background API (serve)"
		serveDesc = fmt.Sprintf("PID %d · %s", m.serveInfo.PID, m.serveInfo.URL)
	}
	panelLabel := "Start Web Panel (Docker)"
	panelDesc := "Deploy self-hosted panel container on port 3777"
	if m.panelInfo.Running {
		panelLabel = "Stop Web Panel (Docker)"
		panelDesc = m.panelInfo.Status
	}
	netDesc := "Configure bind IP, port, LAN nip.io, or Cloudflare DNS"
	if m.netInfo.RouteDomain != "" {
		netDesc = fmt.Sprintf("%s:%d · *.%s", m.netInfo.BindAddress, m.netInfo.Port, m.netInfo.RouteDomain)
	}
	updatesDesc := "All official servers are up to date"
	if len(m.officialUpdates) > 0 {
		updatesDesc = fmt.Sprintf("↑ %d official server(s) have .env updates (shortcut: u)", len(m.officialUpdates))
	}
	return []toolItem{
		{id: "serve", label: serveLabel, desc: serveDesc},
		{id: "network", label: "Network & Routing (IP / DNS)", desc: netDesc},
		{id: "panel", label: panelLabel, desc: panelDesc},
		{id: "catalog", label: "New server from catalog", desc: "Browse official & local profiles (shortcut: n)"},
		{id: "sync", label: "Sync official catalog", desc: "Download and verify latest official profiles"},
		{id: "updates", label: "Official profile updates", desc: updatesDesc},
		{id: "profile", label: "New local profile (.env)", desc: "Create a custom profile in profiles/<name>.env"},
		{id: "doctor", label: "Check runtime (doctor)", desc: "Verify Docker or Podman + Compose availability"},
	}
}

// Logs ------------------------------------------------------------------------

func (m *Model) attachLogs(server string) tea.Cmd {
	if m.logCancel != nil {
		m.logCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.logCancel = cancel
	m.logServer = server
	m.logLines = nil
	m.logErr = ""
	m.logFollow = true
	m.logStartedAt = time.Now()
	m.logCh = make(chan dockerLogLine, 256)
	m.mode = viewLogs

	go m.svc.FollowLogs(ctx, server, m.logCh)
	return tea.Batch(waitLogLineCmd(m.logCh), func() tea.Msg { return logStartedMsg{server: server} })
}

func (m *Model) detachLogs() {
	if m.logCancel != nil {
		m.logCancel()
		m.logCancel = nil
	}
	m.logCh = nil
	if m.mode == viewLogs {
		m.mode = viewTable
	}
}

func (m *Model) appendLogLine(line string) {
	if r := []rune(line); len(r) > maxLogRune {
		line = string(r[:maxLogRune]) + "…"
	}
	m.logLines = append(m.logLines, line)
	if len(m.logLines) > maxLogLines {
		m.logLines = m.logLines[len(m.logLines)-maxLogLines:]
	}
}

func (m *Model) syncLogViewport() {
	m.logVP.SetContent(strings.Join(m.logLines, "\n"))
	if m.logFollow {
		m.logVP.GotoBottom()
	}
}

// Console ---------------------------------------------------------------------

func (m *Model) openConsole(server string) {
	m.conServer = server
	m.conLines = nil
	m.conPast = nil
	m.conPastIx = 0
	m.conBusy = false
	m.conInput.SetValue("")
	m.conInput.Focus()
	m.mode = viewConsole
}

func (m *Model) appendCon(entry conEntry) {
	m.conLines = append(m.conLines, entry)
	if len(m.conLines) > maxConEntrys {
		m.conLines = m.conLines[len(m.conLines)-maxConEntrys:]
	}
}

// refreshBackups re-reads the newest backup for every server. It runs on the
// Update side (once per snapshot), never in View: rendering must not do I/O.
func (m *Model) refreshBackups() {
	for _, s := range m.servers {
		if b, ok := m.svc.LatestBackup(s.Name); ok {
			m.latestBackups[s.Name] = b
		} else {
			delete(m.latestBackups, s.Name)
		}
	}
}

// lastBackupLabel renders the newest backup for the detail pane.
func (m Model) lastBackupLabel(server string) string {
	b, ok := m.latestBackups[server]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s · %s ago", b.Name, formatDuration(time.Since(b.ModTime)))
}

// sortBusyNames gives the status line a stable order across refreshes.
func sortBusyNames(busy map[string]busyAction) []string {
	names := make([]string, 0, len(busy))
	for name := range busy {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// serveStatusLabel marks output that shows the running serve daemon instead of
// an action of this session, so a later status refresh may replace it.
const serveStatusLabel = "API (serve)"

// showServeInOutput keeps the details of a running serve in the output modal,
// so they stay reachable with "o" after the TUI is closed and opened again.
func (m *Model) showServeInOutput() {
	ownsOutput := m.lastLabel == serveStatusLabel || (m.lastOut == "" && m.lastErr == nil)
	if !ownsOutput {
		return
	}
	if !m.serveInfo.Running {
		if m.lastLabel == serveStatusLabel {
			m.lastLabel, m.lastOut = "", ""
		}
		return
	}
	m.lastLabel = serveStatusLabel
	m.lastOut = serveOutput(m.serveInfo)
}
