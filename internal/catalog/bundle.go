package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/d0whc3r/minecraft-servers/config/modpacks"
)

const (
	bundleSchemaVersion = 1
	bundleAsset         = "mcservers-catalog.json"
	maxBundleBytes      = 8 * 1024 * 1024
)

var releaseTagPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

type bundle struct {
	SchemaVersion int               `json:"schemaVersion"`
	Revision      string            `json:"revision"`
	Profiles      map[string]string `json:"profiles"`
}

func cachePath(workspace string) string {
	return filepath.Join(workspace, "cache", bundleAsset)
}

func loadOfficial(workspace, embeddedRevision string) (bundle, error) {
	raw, err := readFile(cachePath(workspace), maxBundleBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return embeddedBundle(embeddedRevision)
	}
	if err != nil {
		return bundle{}, fmt.Errorf("read cached catalog: %w", err)
	}
	cached, err := decodeBundle(raw)
	if err != nil {
		return bundle{}, fmt.Errorf("invalid cached catalog, run mcservers catalog sync: %w", err)
	}
	return cached, nil
}

func embeddedBundle(revision string) (bundle, error) {
	if strings.TrimSpace(revision) == "" {
		return bundle{}, errors.New("built-in catalog revision is required")
	}
	entries, err := fs.ReadDir(modpacks.Profiles, ".")
	if err != nil {
		return bundle{}, fmt.Errorf("read built-in catalog: %w", err)
	}
	profiles := make(map[string]string, len(entries))
	for _, entry := range entries {
		file := entry.Name()
		raw, err := modpacks.Profiles.ReadFile(file)
		if err != nil {
			return bundle{}, fmt.Errorf("read built-in profile %s: %w", file, err)
		}
		profiles[strings.TrimSuffix(file, ".env")] = string(raw)
	}
	result := bundle{SchemaVersion: bundleSchemaVersion, Revision: revision, Profiles: profiles}
	if err := result.validate(); err != nil {
		return bundle{}, fmt.Errorf("validate built-in catalog: %w", err)
	}
	return result, nil
}

// Export writes the release asset from the same embedded profiles shipped in
// the binary. The tag is also used to verify pinned release downloads.
func Export(out io.Writer, releaseTag string) error {
	if !releaseTagPattern.MatchString(releaseTag) {
		return fmt.Errorf("invalid release tag %q", releaseTag)
	}
	ready, err := embeddedBundle(releaseTag)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(out).Encode(ready); err != nil {
		return fmt.Errorf("encode catalog bundle: %w", err)
	}
	return nil
}

func decodeBundle(raw []byte) (bundle, error) {
	var result bundle
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		return bundle{}, fmt.Errorf("decode catalog bundle: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return bundle{}, errors.New("unexpected data after catalog bundle")
	}
	if !releaseTagPattern.MatchString(result.Revision) {
		return bundle{}, fmt.Errorf("invalid release tag %q", result.Revision)
	}
	if err := result.validate(); err != nil {
		return bundle{}, err
	}
	return result, nil
}

func (b bundle) validate() error {
	if b.SchemaVersion != bundleSchemaVersion {
		return fmt.Errorf("unsupported catalog schema version %d", b.SchemaVersion)
	}
	if len(b.Profiles) == 0 {
		return errors.New("catalog contains no profiles")
	}
	for id, raw := range b.Profiles {
		if err := validateProfile(id, []byte(raw)); err != nil {
			return fmt.Errorf("catalog profile %s: %w", id, err)
		}
	}
	return nil
}

func readFile(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return readBounded(file, limit)
}

func readBounded(in io.Reader, limit int64) ([]byte, error) {
	result, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(result)) > limit {
		return nil, fmt.Errorf("file exceeds %d bytes", limit)
	}
	return result, nil
}
