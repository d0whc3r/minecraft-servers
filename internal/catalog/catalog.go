// Package catalog loads the official and workspace-local Minecraft profiles.
package catalog

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	official = "official"
	local    = "local"
)

var profileNamePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
var windowsDevicePattern = regexp.MustCompile(`^(?:con|prn|aux|nul|com[1-9]|lpt[1-9])$`)

// NameValid reports whether name is usable as both a hostname label and a
// directory name on the supported operating systems.
func NameValid(name string) bool {
	return profileNamePattern.MatchString(name) && !windowsDevicePattern.MatchString(name)
}

type Profile struct {
	ID       string
	Source   string
	Revision string
	Env      []byte
}

type Catalog struct {
	profiles []Profile
}

// Open loads the cached official catalog (if synced) or the built-in release
// profiles, together with local user profiles. It needs no network access.
func Open(workspace, embeddedRevision string) (Catalog, error) {
	officialBundle, err := loadOfficial(workspace, embeddedRevision)
	if err != nil {
		return Catalog{}, err
	}

	profiles := make([]Profile, 0, len(officialBundle.Profiles))
	for id, raw := range officialBundle.Profiles {
		profiles = append(profiles, Profile{ID: id, Source: official, Revision: officialBundle.Revision, Env: []byte(raw)})
	}

	localProfiles, err := loadLocal(filepath.Join(workspace, "profiles"))
	if err != nil {
		return Catalog{}, err
	}
	profiles = append(profiles, localProfiles...)
	slices.SortFunc(profiles, func(a, b Profile) int {
		if byID := strings.Compare(a.ID, b.ID); byID != 0 {
			return byID
		}
		return strings.Compare(a.Source, b.Source)
	})
	return Catalog{profiles: profiles}, nil
}

func (c Catalog) List() []Profile {
	return slices.Clone(c.profiles)
}

// Resolve accepts an unqualified ID or an explicit official: or local: ID.
func (c Catalog) Resolve(selector string) (Profile, error) {
	var source string
	id := selector
	if prefix, name, qualified := strings.Cut(selector, ":"); qualified {
		if prefix != official && prefix != local {
			return Profile{}, fmt.Errorf("invalid profile source %q (expected official or local)", prefix)
		}
		source, id = prefix, name
	}
	if !NameValid(id) {
		return Profile{}, fmt.Errorf("invalid profile name %q", id)
	}

	var match Profile
	for _, profile := range c.profiles {
		if profile.ID != id || (source != "" && profile.Source != source) {
			continue
		}
		if match.ID != "" {
			return Profile{}, fmt.Errorf("profile %q is ambiguous, choose official:%s or local:%s", id, id, id)
		}
		match = profile
	}
	if match.ID == "" {
		return Profile{}, fmt.Errorf("profile %q does not exist", selector)
	}
	return match, nil
}

func loadLocal(dir string) ([]Profile, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read local profiles: %w", err)
	}
	var profiles []Profile
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".env") {
			continue
		}
		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf("local profile %s must be a regular file", name)
		}
		id := strings.TrimSuffix(name, ".env")
		raw, err := readFile(filepath.Join(dir, name), maxProfileBytes)
		if err != nil {
			return nil, fmt.Errorf("read local profile %s: %w", id, err)
		}
		if err := validateProfile(id, raw); err != nil {
			return nil, fmt.Errorf("local profile %s: %w", id, err)
		}
		profiles = append(profiles, Profile{ID: id, Source: local, Revision: fmt.Sprintf("sha256:%x", sha256.Sum256(raw)), Env: raw})
	}
	return profiles, nil
}

func validateProfile(id string, raw []byte) error {
	if !NameValid(id) {
		return fmt.Errorf("invalid profile name %q", id)
	}
	env, err := ParseEnv(raw)
	if err != nil {
		return err
	}
	for _, key := range []string{"TYPE", "VERSION", "MEMORY"} {
		if env[key] == "" {
			return fmt.Errorf("required setting %s is missing", key)
		}
	}
	return nil
}
