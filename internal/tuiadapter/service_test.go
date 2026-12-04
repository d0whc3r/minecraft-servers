package tuiadapter

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/d0whc3r/minecraft-servers/apps/tui/pkg/domain"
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
		Env:      []byte("TYPE=VANILLA\nVERSION=1.21.4\nMEMORY=4G\nRCON_PORT=25575\n"),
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
