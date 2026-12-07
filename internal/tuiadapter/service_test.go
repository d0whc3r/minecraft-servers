package tuiadapter

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/ui"
	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

func TestSnapshotAndBackup(t *testing.T) {
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatalf("init workspace: %v", err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	prof := catalog.Profile{
		ID:       "vanilla",
		Source:   "official",
		Revision: "v1.0.0",
		Env:      []byte("TYPE=VANILLA\nVERSION=1.21.4\nMEMORY=4G\n"),
	}
	if err := ws.Create("survival", prof); err != nil {
		t.Fatalf("create instance: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "servers", "survival", "data", "level.dat"), []byte("world"), 0o600); err != nil {
		t.Fatalf("seed world data: %v", err)
	}

	svc := Service{
		Workspace: ws,
		statesFn: func(context.Context) (map[string]standalone.ContainerInfo, error) {
			return map[string]standalone.ContainerInfo{
				"survival": {
					State:  "running",
					Health: "healthy",
					Status: "Up 2 hours (healthy)",
					Route:  "survival.localhost",
				},
			}, nil
		},
	}

	servers, err := svc.Snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	got := servers[0]
	if got.Name != "survival" || got.State != "running" || got.Health != "healthy" || got.Route != "survival.localhost" {
		t.Fatalf("unexpected server snapshot: %+v", got)
	}

	if _, ok := svc.LatestBackup("survival"); ok {
		t.Fatal("expected no backup initially")
	}
	out, err := svc.RunAction(domain.ActionBackup, "survival")
	if err != nil {
		t.Fatalf("backup action: %v (output: %s)", err, out)
	}
	b, ok := svc.LatestBackup("survival")
	if !ok || b.Name == "" {
		t.Fatalf("expected created backup, got ok=%v backup=%+v", ok, b)
	}
}

func TestOpenOrPendingAndWorkspaceOperations(t *testing.T) {
	dir := t.TempDir()

	svc, err := OpenOrPending(dir, "v1.0.0")
	if err != nil {
		t.Fatalf("OpenOrPending: %v", err)
	}
	if svc.Initialized() {
		t.Fatal("expected uninitialized workspace before InitWorkspace")
	}
	if err := svc.InitWorkspace(); err != nil {
		t.Fatalf("InitWorkspace: %v", err)
	}
	if !svc.Initialized() {
		t.Fatal("expected initialized workspace after InitWorkspace")
	}

	profiles, err := svc.ListCatalog()
	if err != nil {
		t.Fatalf("ListCatalog: %v", err)
	}
	if len(profiles) == 0 {
		t.Fatal("expected embedded official catalog profiles")
	}

	if _, err := svc.CreateLocalProfile("my-paper", "PAPER", "1.21.4", "4G"); err != nil {
		t.Fatalf("CreateLocalProfile: %v", err)
	}
	if _, err := svc.CreateServer("test-paper", "local:my-paper"); err != nil {
		t.Fatalf("CreateServer: %v", err)
	}

	svc.statesFn = func(context.Context) (map[string]standalone.ContainerInfo, error) {
		return map[string]standalone.ContainerInfo{}, nil
	}
	servers, err := svc.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if len(servers) != 1 || servers[0].Name != "test-paper" {
		t.Fatalf("unexpected servers after create: %+v", servers)
	}

	info, err := svc.ServeStatus()
	if err != nil {
		t.Fatalf("ServeStatus: %v", err)
	}
	if info.Running {
		t.Fatal("expected serve not running initially")
	}
}

func TestListBackupAndRestoreServers(t *testing.T) {
	dir := t.TempDir()
	if err := standalone.Init(dir); err != nil {
		t.Fatal(err)
	}
	ws, err := standalone.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"alpha", "beta"} {
		prof := catalog.Profile{
			ID:       name,
			Source:   "local",
			Revision: "r1",
			Env:      []byte("TYPE=VANILLA\nVERSION=1.21.4\nMEMORY=2G\n"),
		}
		if err := ws.Create(name, prof); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "servers", name, "data", "level.dat"), []byte("orig-"+name), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	svc := &Service{
		Workspace:   ws,
		dir:         dir,
		initialized: true,
		statesFn: func(context.Context) (map[string]standalone.ContainerInfo, error) {
			return map[string]standalone.ContainerInfo{}, nil
		},
	}

	infos, err := svc.ListServerBackups(nil)
	if err != nil {
		t.Fatalf("ListServerBackups: %v", err)
	}
	if len(infos) != 2 || infos[0].Server != "alpha" || infos[0].BackupCount != 0 || infos[0].DataBytes == 0 {
		t.Fatalf("unexpected initial backup infos: %+v", infos)
	}

	out, err := svc.BackupServers([]string{"alpha", "beta"}, false)
	if err != nil {
		t.Fatalf("BackupServers: %v (out: %s)", err, out)
	}

	infos, err = svc.ListServerBackups([]string{"alpha", "beta"})
	if err != nil {
		t.Fatalf("ListServerBackups after backup: %v", err)
	}
	if infos[0].BackupCount != 1 || infos[1].BackupCount != 1 {
		t.Fatalf("expected 1 backup per server, got %+v", infos)
	}

	for _, name := range []string{"alpha", "beta"} {
		if err := os.WriteFile(filepath.Join(dir, "servers", name, "data", "level.dat"), []byte("changed"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	out, err = svc.RestoreServers([]ui.RestoreItem{
		{Server: "alpha", File: infos[0].Backups[0].File},
		{Server: "beta", File: infos[1].Backups[0].File},
	}, false)
	if err != nil {
		t.Fatalf("RestoreServers: %v (out: %s)", err, out)
	}
	for _, name := range []string{"alpha", "beta"} {
		got, err := os.ReadFile(filepath.Join(dir, "servers", name, "data", "level.dat"))
		if err != nil || string(got) != "orig-"+name {
			t.Fatalf("server %s restored data = %q (err %v), want orig-%s", name, string(got), err, name)
		}
	}
}
