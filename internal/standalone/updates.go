package standalone

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

// EnvChange describes one key difference between a server's frozen profile.env
// and the latest official catalog profile.
type EnvChange struct {
	Key         string
	Kind        string // "added", "changed", "removed"
	CurrentVal  string
	OfficialVal string
}

// ProfileUpdate summarizes available official catalog changes for one server.
type ProfileUpdate struct {
	ServerName      string
	ProfileID       string
	CurrentRevision string
	LatestRevision  string
	Changes         []EnvChange
}

// OfficialUpdateResult reports what was backed up and updated when applying an official profile.
type OfficialUpdateResult struct {
	ServerName    string
	ProfileID     string
	Revision      string
	ProfileBackup string
	WorldBackup   string
}

// DiffEnv computes sorted key-by-key differences from current to official env maps.
func DiffEnv(current, official map[string]string) []EnvChange {
	keysSet := make(map[string]struct{}, len(current)+len(official))
	for k := range current {
		keysSet[k] = struct{}{}
	}
	for k := range official {
		keysSet[k] = struct{}{}
	}
	keys := make([]string, 0, len(keysSet))
	for k := range keysSet {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var changes []EnvChange
	for _, k := range keys {
		cur, hasCur := current[k]
		off, hasOff := official[k]
		switch {
		case !hasCur && hasOff:
			changes = append(changes, EnvChange{Key: k, Kind: "added", OfficialVal: off})
		case hasCur && !hasOff:
			changes = append(changes, EnvChange{Key: k, Kind: "removed", CurrentVal: cur})
		case cur != off:
			changes = append(changes, EnvChange{Key: k, Kind: "changed", CurrentVal: cur, OfficialVal: off})
		}
	}
	return changes
}

// CheckOfficialUpdates compares every workspace server created from an official
// profile against the latest official catalog and returns those with differences.
func (w Workspace) CheckOfficialUpdates(cat catalog.Catalog) ([]ProfileUpdate, error) {
	instances, err := w.ListInstances()
	if err != nil {
		return nil, err
	}
	var updates []ProfileUpdate
	for _, inst := range instances {
		if inst.ProfileSource != "official" || inst.ProfileID == "" {
			continue
		}
		official, err := cat.Resolve("official:" + inst.ProfileID)
		if err != nil {
			continue
		}
		officialEnv, err := catalog.ParseEnv(official.Env)
		if err != nil {
			continue
		}
		changes := DiffEnv(inst.Env, officialEnv)
		if len(changes) == 0 && inst.ProfileRevision == official.Revision {
			continue
		}
		// Only surface an update when there are actual .env differences.
		if len(changes) == 0 {
			continue
		}
		updates = append(updates, ProfileUpdate{
			ServerName:      inst.Name,
			ProfileID:       inst.ProfileID,
			CurrentRevision: inst.ProfileRevision,
			LatestRevision:  official.Revision,
			Changes:         changes,
		})
	}
	return updates, nil
}

// ApplyOfficialUpdate backs up the server's current profile.env (and world data
// when non-empty) before updating servers/<name>/profile.env and profile.json to
// the latest official catalog version.
func (w Workspace) ApplyOfficialUpdate(
	ctx context.Context,
	name string,
	official catalog.Profile,
	out io.Writer,
) (OfficialUpdateResult, error) {
	if !catalog.NameValid(name) {
		return OfficialUpdateResult{}, fmt.Errorf("invalid server name %q", name)
	}
	if _, err := w.serverValues(official.Env); err != nil {
		return OfficialUpdateResult{}, fmt.Errorf("invalid official profile %s: %w", official.ID, err)
	}

	dir, _, err := w.readServer(name)
	if err != nil {
		return OfficialUpdateResult{}, err
	}

	// Create a full world backup first (outside w.lock because Backup acquires w.lock).
	var worldBackup string
	if dirHasEntries(filepath.Join(dir, "data")) {
		bInfo, err := w.Backup(ctx, name, out)
		if err != nil {
			return OfficialUpdateResult{}, fmt.Errorf("backup world before profile update: %w", err)
		}
		worldBackup = bInfo.File
	}

	unlock, err := w.lock()
	if err != nil {
		return OfficialUpdateResult{}, err
	}
	defer unlock()

	backupsDir := filepath.Join(dir, "backups")
	if err := os.MkdirAll(backupsDir, 0o700); err != nil {
		return OfficialUpdateResult{}, err
	}
	currentPath := filepath.Join(dir, profileFile)
	currentRaw, err := os.ReadFile(currentPath)
	if err != nil {
		return OfficialUpdateResult{}, err
	}

	ts := time.Now().UTC().Format("20060102-150405")
	profileBakName := fmt.Sprintf("profile-%s.env.bak", ts)
	profileBakPath := filepath.Join(backupsDir, profileBakName)
	if err := os.WriteFile(profileBakPath, currentRaw, 0o600); err != nil {
		return OfficialUpdateResult{}, fmt.Errorf("backup current profile.env: %w", err)
	}

	tmpProfile := currentPath + ".tmp"
	if err := os.WriteFile(tmpProfile, official.Env, 0o600); err != nil {
		return OfficialUpdateResult{}, err
	}
	if err := os.Rename(tmpProfile, currentPath); err != nil {
		return OfficialUpdateResult{}, err
	}

	if err := writeJSON(filepath.Join(dir, provenanceFile), provenance{
		ID:       official.ID,
		Source:   official.Source,
		Revision: official.Revision,
	}); err != nil {
		return OfficialUpdateResult{}, err
	}

	if out != nil {
		fmt.Fprintf(out, "Backed up previous profile.env to %s.\n", profileBakName)
		if worldBackup != "" {
			fmt.Fprintf(out, "Backed up world data to %s.\n", worldBackup)
		}
		fmt.Fprintf(out, "Updated %s to official:%s (%s).\n", name, official.ID, official.Revision)
	}

	return OfficialUpdateResult{
		ServerName:    name,
		ProfileID:     official.ID,
		Revision:      official.Revision,
		ProfileBackup: profileBakName,
		WorldBackup:   worldBackup,
	}, nil
}

func dirHasEntries(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) > 0
}
