package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/docker"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
)

// dockerLogLine aliases the adapter type so the model can hold a channel of
// log lines without importing docker anywhere else.
type dockerLogLine = docker.LogLine

// Messages --------------------------------------------------------------------

type actionDoneMsg struct {
	action domain.Action
	server string // "" for global actions
	err    error
	output string
}

type serversMsg struct {
	servers []domain.Server
	err     error
}

type tickMsg struct{}

type rconDoneMsg struct {
	server  string
	command string
	output  string
	err     error
}

type playersMsg struct {
	server string
	output string
	err    error
}

type logLineMsg struct {
	ch   chan dockerLogLine // stream the line belongs to
	line dockerLogLine
}
type logStartedMsg struct{ server string }
type logClosedMsg struct{ ch chan dockerLogLine }

type initWorkspaceDoneMsg struct {
	err error
}

type catalogLoadedMsg struct {
	profiles []CatalogProfile
	err      error
}

type createServerDoneMsg struct {
	name       string
	selector   string
	startAfter bool
	output     string
	err        error
}

type deleteServerDoneMsg struct {
	name   string
	output string
	err    error
}

type workspaceStatusMsg struct {
	serve      ServeInfo
	serveErr   error
	panel      PanelInfo
	panelErr   error
	network    NetworkInfo
	netErr     error
	updates    []OfficialUpdate
	updatesErr error
}

type serverConfigLoadedMsg struct {
	cfg ServerConfig
	err error
}

type serverBackupsLoadedMsg struct {
	infos []ServerBackupInfo
	err   error
}

type toolActionDoneMsg struct {
	label  string
	output string
	err    error
	serve  *ServeInfo
}

// Commands --------------------------------------------------------------------

func refreshCmd(svc Service) tea.Cmd {
	return func() tea.Msg {
		servers, err := svc.Snapshot()
		return serversMsg{servers: servers, err: err}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

// runActionCmd runs a management script asynchronously and reports the result
// through actionDoneMsg.
func runActionCmd(svc Service, action domain.Action, server string) tea.Cmd {
	return func() tea.Msg {
		output, err := svc.RunAction(action, server)
		return actionDoneMsg{action: action, server: server, err: err, output: output}
	}
}

func rconCmd(svc Service, server, command string) tea.Cmd {
	return func() tea.Msg {
		output, err := svc.Rcon(context.Background(), server, command)
		return rconDoneMsg{server: server, command: command, output: output, err: err}
	}
}

func playersCmd(svc Service, server string) tea.Cmd {
	return func() tea.Msg {
		output, err := svc.Players(context.Background(), server)
		return playersMsg{server: server, output: output, err: err}
	}
}

// waitLogLineCmd blocks until the next log line (or channel close) is ready;
// the model re-arms it after every logLineMsg it processes. Messages carry the
// channel so the model can drop anything from a stream it already detached.
func waitLogLineCmd(ch chan dockerLogLine) tea.Cmd {
	return func() tea.Msg {
		line, ok := <-ch
		if !ok {
			return logClosedMsg{ch: ch}
		}
		return logLineMsg{ch: ch, line: line}
	}
}

func initWorkspaceCmd(ws WorkspaceService) tea.Cmd {
	return func() tea.Msg {
		return initWorkspaceDoneMsg{err: ws.InitWorkspace()}
	}
}

func loadCatalogCmd(ws WorkspaceService) tea.Cmd {
	return func() tea.Msg {
		profiles, err := ws.ListCatalog()
		return catalogLoadedMsg{profiles: profiles, err: err}
	}
}

func createServerCmd(ws WorkspaceService, name, selector string, startAfter bool) tea.Cmd {
	return func() tea.Msg {
		out, err := ws.CreateServer(name, selector)
		return createServerDoneMsg{
			name:       name,
			selector:   selector,
			startAfter: startAfter,
			output:     out,
			err:        err,
		}
	}
}

func deleteServerCmd(ws WorkspaceService, name string) tea.Cmd {
	return func() tea.Msg {
		out, err := ws.DeleteServer(name)
		return deleteServerDoneMsg{name: name, output: out, err: err}
	}
}

func workspaceStatusCmd(ws WorkspaceService) tea.Cmd {
	return func() tea.Msg {
		serve, serveErr := ws.ServeStatus()
		panel, panelErr := ws.PanelStatus()
		network, netErr := ws.NetworkInfo()
		updates, updatesErr := ws.CheckOfficialUpdates()
		return workspaceStatusMsg{
			serve:      serve,
			serveErr:   serveErr,
			panel:      panel,
			panelErr:   panelErr,
			network:    network,
			netErr:     netErr,
			updates:    updates,
			updatesErr: updatesErr,
		}
	}
}

func startServeCmd(ws WorkspaceService, opts ServeOptions) tea.Cmd {
	return func() tea.Msg {
		info, err := ws.StartServe(opts)
		out := ""
		if err == nil {
			out = serveOutput(info)
		}
		return toolActionDoneMsg{label: "start serve", output: out, err: err, serve: &info}
	}
}

// serveOutput formats the connection details of a running `mcservers serve`
// for the output modal, without truncating the URLs or the token.
func serveOutput(info ServeInfo) string {
	out := "API running at " + info.URL
	if info.TunnelProvider != "" {
		out += "\nTunnel: " + info.TunnelProvider
	}
	if info.TunnelURL != "" {
		out += "\nTunnel URL: " + info.TunnelURL
	}
	return out + "\nBearer token: " + info.Token + "\nLog: " + info.LogFile
}

func loadServerConfigCmd(ws WorkspaceService, name string) tea.Cmd {
	return func() tea.Msg {
		cfg, err := ws.GetServerConfig(name)
		return serverConfigLoadedMsg{cfg: cfg, err: err}
	}
}

func loadServerBackupsCmd(ws WorkspaceService, servers []string) tea.Cmd {
	return func() tea.Msg {
		infos, err := ws.ListServerBackups(servers)
		return serverBackupsLoadedMsg{infos: infos, err: err}
	}
}

func toolActionCmd(label string, fn func() (string, error)) tea.Cmd {
	return func() tea.Msg {
		out, err := fn()
		return toolActionDoneMsg{label: label, output: out, err: err}
	}
}
