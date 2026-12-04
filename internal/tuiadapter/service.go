// Package tuiadapter adapts a standalone Workspace to the TUI's ui.Service interface.
package tuiadapter

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/backups"
	tuidocker "github.com/d0whc3r/minecraft-servers/apps/tui/pkg/docker"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/ui"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

// Service implements ui.Service backed by a standalone Workspace (no repo scripts required).
type Service struct {
	Workspace standalone.Workspace
	// statesFn overrides Docker state inspection in tests.
	statesFn func(context.Context) (map[string]standalone.ContainerInfo, error)
}

var _ ui.Service = Service{}

// New returns a TUI service wired to a standalone Workspace.
func New(ws standalone.Workspace) Service {
	return Service{Workspace: ws}
}

// Snapshot lists every server in the workspace merged with live Docker state.
func (s Service) Snapshot() ([]domain.Server, error) {
	instances, err := s.Workspace.ListInstances()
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
			RconPort:   inst.RconPort,
			RconEnable: inst.RconEnable,
		})
	}

	var rawStates map[string]standalone.ContainerInfo
	if s.statesFn != nil {
		rawStates, err = s.statesFn(context.Background())
	} else {
		rawStates, err = s.Workspace.ContainerStates(context.Background())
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
	return domain.Merge(configs, states, s.Workspace.RouteDomain()), nil
}

// RunAction runs a lifecycle or backup operation on one or all workspace servers.
func (s Service) RunAction(action domain.Action, server string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), action.Timeout())
	defer cancel()

	var buf bytes.Buffer
	switch action {
	case domain.ActionStart:
		err := s.Workspace.Start(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionStop:
		err := s.Workspace.Stop(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionRestart:
		err := s.Workspace.Restart(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionBackup:
		_, err := s.Workspace.Backup(ctx, server, &buf)
		return strings.TrimSpace(buf.String()), err
	case domain.ActionStartAll:
		instances, err := s.Workspace.ListInstances()
		if err != nil {
			return "", err
		}
		for _, inst := range instances {
			if err := s.Workspace.Start(ctx, inst.Name, &buf); err != nil {
				return strings.TrimSpace(buf.String()), fmt.Errorf("start %s: %w", inst.Name, err)
			}
		}
		return strings.TrimSpace(buf.String()), nil
	case domain.ActionStopAll:
		instances, err := s.Workspace.ListInstances()
		if err != nil {
			return "", err
		}
		for _, inst := range instances {
			if err := s.Workspace.Stop(ctx, inst.Name, &buf); err != nil {
				return strings.TrimSpace(buf.String()), fmt.Errorf("stop %s: %w", inst.Name, err)
			}
		}
		return strings.TrimSpace(buf.String()), nil
	default:
		return "", fmt.Errorf("unsupported action %q", action)
	}
}

// FollowLogs streams container logs into ch until ctx is cancelled.
func (s Service) FollowLogs(ctx context.Context, server string, ch chan<- tuidocker.LogLine) {
	defer close(ch)
	err := s.Workspace.FollowContainerLogs(ctx, server, 400, func(line string) {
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
func (s Service) Rcon(ctx context.Context, server, command string) (string, error) {
	return s.Workspace.Rcon(ctx, server, command)
}

// Players returns the raw `rcon-cli list` output.
func (s Service) Players(ctx context.Context, server string) (string, error) {
	return s.Workspace.Rcon(ctx, server, "list")
}

// LatestBackup returns the most recent backup archive for server.
func (s Service) LatestBackup(server string) (backups.Backup, bool) {
	list, err := s.Workspace.ListBackups(server)
	if err != nil || len(list) == 0 {
		return backups.Backup{}, false
	}
	latest := list[0]
	return backups.Backup{
		Name:    latest.File,
		ModTime: latest.Modified,
	}, true
}
