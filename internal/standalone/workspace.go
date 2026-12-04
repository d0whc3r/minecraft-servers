// Package standalone manages the Docker Compose workspace of the mcservers executable.
package standalone

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

const (
	workspaceDir    = ".mcservers"
	workspaceConfig = "workspace.json"
	sharedEnv       = "shared.env"
	defaultsEnv     = "defaults.env"
	defaultServer   = "default-server"
	profileFile     = "profile.env"
	provenanceFile  = "profile.json"
	localAddress    = "127.0.0.1"
	defaultPort     = 25565
)

const defaultsEnvTemplate = `# General Minecraft server defaults for this workspace.
# Load order: .mcservers/shared.env -> defaults.env -> servers/<name>/profile.env
# Any variable defined in a server's profile.env overrides the value set here.
# Uncomment and adjust the settings you want to apply across all servers.

# Timezone for server logs and schedules
#TZ=UTC

# Require Mojang/Microsoft account authentication (set false for offline LAN servers)
#ONLINE_MODE=true

# World gameplay defaults
#DIFFICULTY=normal
#MAX_PLAYERS=20
#VIEW_DISTANCE=10
#ALLOW_FLIGHT=true

# JVM and log defaults
#MEMORY=4G
#JAVA_VERSION=java21
#USE_AIKAR_FLAGS=true
#ENABLE_ROLLING_LOGS=true
#DOCKER_MEM_LIMIT=6g

# RCON defaults
#ENABLE_RCON=true
#BROADCAST_RCON_TO_OPS=false

# CurseForge API key (required for AUTO_CURSEFORGE modpacks)
#CF_API_KEY=
`

var workspacePrefixPattern = regexp.MustCompile(`^mcservers-[0-9a-f]{12}$`)

type settings struct {
	Project     string `json:"project"`
	RouteDomain string `json:"routeDomain"`
	BindAddress string `json:"bindAddress"`
	Port        int    `json:"port"`
}

type provenance struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Revision string `json:"revision"`
}

// Workspace is an initialized collection of standalone Minecraft instances.
type Workspace struct {
	dir      string
	settings settings
}

// Init creates a workspace with EULA acceptance and a random RCON password.
func Init(dir string) error {
	if _, err := Open(dir); err == nil {
		_, err := EnsureDefaultsEnv(dir)
		return err
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	var projectID [6]byte
	var password [24]byte
	if _, err := rand.Read(projectID[:]); err != nil {
		return fmt.Errorf("generate workspace ID: %w", err)
	}
	if _, err := rand.Read(password[:]); err != nil {
		return fmt.Errorf("generate RCON password: %w", err)
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, name := range []string{"servers", "profiles"} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o700); err != nil {
			return err
		}
	}

	controlDir := filepath.Join(dir, workspaceDir)
	staging, err := os.MkdirTemp(dir, ".mcservers-init-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	env := "EULA=TRUE\nONLINE_MODE=true\nRCON_PASSWORD=" + hex.EncodeToString(password[:]) + "\n"
	if runtime.GOOS == "linux" && os.Getuid() > 0 {
		env += fmt.Sprintf("UID=%d\nGID=%d\n", os.Getuid(), os.Getgid())
	}
	if err := os.WriteFile(filepath.Join(staging, sharedEnv), []byte(env), 0o600); err != nil {
		return err
	}
	cfg := settings{
		Project:     "mcservers-" + hex.EncodeToString(projectID[:]),
		RouteDomain: "localhost",
		BindAddress: localAddress,
		Port:        defaultPort,
	}
	if err := writeJSON(filepath.Join(staging, workspaceConfig), cfg); err != nil {
		return err
	}
	if err := os.Rename(staging, controlDir); err != nil {
		if _, openErr := Open(dir); openErr == nil {
			_, err := EnsureDefaultsEnv(dir)
			return err
		}
		return fmt.Errorf("initialize workspace configuration in %s: %w", controlDir, err)
	}
	_, err = EnsureDefaultsEnv(dir)
	return err
}

// DefaultsEnvPath returns the path to the workspace's general defaults.env file.
func (w Workspace) DefaultsEnvPath() string {
	return filepath.Join(w.dir, defaultsEnv)
}

// EnsureDefaultsEnv creates <workspace>/defaults.env with commented general defaults
// if it does not already exist. Existing files are never overwritten.
func (w Workspace) EnsureDefaultsEnv() (bool, error) {
	return EnsureDefaultsEnv(w.dir)
}

// EnsureDefaultsEnv creates <dir>/defaults.env with commented general defaults
// if it does not already exist. Existing files are never overwritten.
func EnsureDefaultsEnv(dir string) (bool, error) {
	path := filepath.Join(dir, defaultsEnv)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		return false, fmt.Errorf("create %s: %w", path, err)
	}
	_, writeErr := f.WriteString(defaultsEnvTemplate)
	closeErr := f.Close()
	if writeErr != nil {
		return false, fmt.Errorf("write %s: %w", path, writeErr)
	}
	if closeErr != nil {
		return false, fmt.Errorf("close %s: %w", path, closeErr)
	}
	return true, nil
}

// Open reads the Docker routing settings for an initialized workspace.
func Open(dir string) (Workspace, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Workspace{}, fmt.Errorf("resolve workspace path: %w", err)
	}
	file := filepath.Join(abs, workspaceDir, workspaceConfig)
	raw, err := os.ReadFile(file)
	if err != nil {
		return Workspace{}, fmt.Errorf("read workspace (run mcservers init first): %w", err)
	}
	var cfg settings
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Workspace{}, fmt.Errorf("read %s: %w", file, err)
	}
	if err := cfg.validate(); err != nil {
		return Workspace{}, fmt.Errorf("invalid %s: %w", file, err)
	}
	return Workspace{dir: abs, settings: cfg}, nil
}

func (s settings) validate() error {
	if !workspacePrefixPattern.MatchString(s.Project) {
		return errors.New("invalid project ID")
	}
	if net.ParseIP(s.BindAddress) == nil {
		return errors.New("bindAddress must be an IPv4 or IPv6 address")
	}
	if s.Port < 1 || s.Port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	for label := range strings.SplitSeq(s.RouteDomain, ".") {
		if !catalog.NameValid(label) {
			return errors.New("routeDomain must be a hostname with lowercase DNS labels")
		}
	}
	return nil
}

// Create freezes a profile and its provenance in a new server directory.
func (w Workspace) Create(name string, profile catalog.Profile) error {
	if !catalog.NameValid(name) {
		return fmt.Errorf("invalid server name %q: use a lowercase hostname label", name)
	}
	if _, err := w.serverValues(profile.Env); err != nil {
		return fmt.Errorf("invalid profile %s: %w", profile.ID, err)
	}
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()

	servers := filepath.Join(w.dir, "servers")
	dest := filepath.Join(servers, name)
	if _, err := os.Lstat(dest); err == nil {
		return fmt.Errorf("server %s already exists", name)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	staging, err := os.MkdirTemp(servers, ".new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	for _, child := range []string{"data", "mods", "backups"} {
		if err := os.Mkdir(filepath.Join(staging, child), 0o700); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(staging, profileFile), profile.Env, 0o600); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(staging, provenanceFile), provenance{
		ID: profile.ID, Source: profile.Source, Revision: profile.Revision,
	}); err != nil {
		return err
	}
	return os.Rename(staging, dest)
}

func (w Workspace) lock() (func(), error) {
	lock := filepath.Join(w.dir, workspaceDir, "operation.lock")
	if err := os.Mkdir(lock, 0o700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("workspace operation in progress; if a process was interrupted, remove %s once it is stopped", lock)
		}
		return nil, err
	}
	return func() {
		if err := os.Remove(lock); err != nil {
			fmt.Fprintln(os.Stderr, "release workspace lock:", err)
		}
	}, nil
}

func (w Workspace) serverValues(raw []byte) (map[string]string, error) {
	values, err := catalog.ParseEnv(raw)
	if err != nil {
		return nil, err
	}
	if values["TYPE"] == "" || values["VERSION"] == "" {
		return nil, errors.New("TYPE and VERSION are required")
	}
	if _, err := memoryLimit(values["MEMORY"]); err != nil {
		return nil, err
	}
	if value := values["RCON_PORT"]; value != "" {
		if port, err := strconv.Atoi(value); err != nil || port < 1 || port > 65535 {
			return nil, errors.New("RCON_PORT must be between 1 and 65535")
		}
	}
	return values, nil
}

func writeJSON(file string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(raw, '\n'), 0o600)
}
