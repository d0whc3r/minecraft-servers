package standalone

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

// Instance describes one server directory inside a standalone workspace.
type Instance struct {
	Name            string
	Type            string
	Version         string
	Memory          string
	RconEnable      bool
	MaxPlayers      int
	Difficulty      string
	MOTD            string
	Route           string
	ProfileID       string
	ProfileSource   string
	ProfileRevision string
	Env             map[string]string
}

// ContainerInfo holds live Docker runtime details for a workspace server.
type ContainerInfo struct {
	State  string
	Health string
	Status string
	Route  string
}

// ResourceStats holds live CPU and memory usage for a running container.
type ResourceStats struct {
	CPUPerc  *float64
	MemUsed  string
	MemLimit string
	MemPerc  *float64
}

// BackupInfo describes one .tar.gz archive in a server's backups directory.
type BackupInfo struct {
	File        string    `json:"file"`
	Path        string    `json:"-"`
	SizeBytes   int64     `json:"sizeBytes"`
	Modified    time.Time `json:"modified"`
	HasChecksum bool      `json:"hasChecksum"`
}

// ChecksumStatus reports the result of verifying a backup's .sha256 sidecar.
type ChecksumStatus string

const (
	ChecksumValid    ChecksumStatus = "valid"
	ChecksumMissing  ChecksumStatus = "missing"
	ChecksumMismatch ChecksumStatus = "mismatch"
)

var (
	dockerHealthRe = regexp.MustCompile(`\((?:health: )?(healthy|unhealthy|starting)\)`)
	ansiEscapeRe   = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	backupNameRe   = regexp.MustCompile(`^[a-zA-Z0-9._-]+\.tar\.gz$`)
)

// Dir returns the absolute workspace directory path.
func (w Workspace) Dir() string { return w.dir }

// RouteDomain returns the configured mc-router domain.
func (w Workspace) RouteDomain() string { return w.settings.RouteDomain }

// Port returns the configured mc-router port.
func (w Workspace) Port() int { return w.settings.Port }

// BindAddress returns the configured mc-router bind address.
func (w Workspace) BindAddress() string { return w.settings.BindAddress }

// ContainerName returns the Docker container name for a workspace server.
func (w Workspace) ContainerName(name string) string { return w.project(name) }

// ListInstances returns all configured servers in the workspace, sorted by name.
func (w Workspace) ListInstances() ([]Instance, error) {
	serversDir := filepath.Join(w.dir, "servers")
	entries, err := os.ReadDir(serversDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Instance
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		inst, err := w.Instance(entry.Name())
		if err != nil {
			continue
		}
		out = append(out, inst)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Instance loads metadata for one named server in the workspace.
func (w Workspace) Instance(name string) (Instance, error) {
	dir, values, err := w.readServer(name)
	if err != nil {
		return Instance{}, err
	}
	var prov provenance
	if raw, err := os.ReadFile(filepath.Join(dir, provenanceFile)); err == nil {
		_ = json.Unmarshal(raw, &prov)
	}
	maxPlayers := 20
	if n, err := strconv.Atoi(values["MAX_PLAYERS"]); err == nil && n > 0 {
		maxPlayers = n
	}
	rconEnable := !strings.EqualFold(values["ENABLE_RCON"], "false")
	route := name + "." + w.settings.RouteDomain
	if w.settings.Port != defaultPort {
		route = fmt.Sprintf("%s:%d", route, w.settings.Port)
	}
	return Instance{
		Name:            name,
		Type:            values["TYPE"],
		Version:         values["VERSION"],
		Memory:          values["MEMORY"],
		RconEnable:      rconEnable,
		MaxPlayers:      maxPlayers,
		Difficulty:      values["DIFFICULTY"],
		MOTD:            values["MOTD"],
		Route:           route,
		ProfileID:       prov.ID,
		ProfileSource:   prov.Source,
		ProfileRevision: prov.Revision,
		Env:             values,
	}, nil
}

// Delete removes a stopped instance's container (if any) and its directory.
func (w Workspace) Delete(ctx context.Context, name string) error {
	if !catalog.NameValid(name) {
		return fmt.Errorf("invalid server name %q", name)
	}
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()

	dest := filepath.Join(w.dir, "servers", name)
	if _, err := os.Stat(filepath.Join(dest, profileFile)); err != nil {
		return fmt.Errorf("server %s not found: %w", name, err)
	}
	states, err := w.ContainerStates(ctx)
	if err == nil {
		if st, ok := states[name]; ok && (st.State == "running" || st.State == "restarting") {
			return fmt.Errorf("server %s is running; stop it before deleting", name)
		}
		if _, ok := states[name]; ok {
			_, _ = dockerOutput(ctx, "rm", "-f", w.project(name))
		}
	}
	return removeDirForce(ctx, dest)
}

// removeDirForce deletes a server directory even when container-created files
// inside data/ have read-only permissions or non-host UIDs (Docker root / Podman subuid).
func removeDirForce(ctx context.Context, dest string) error {
	err := os.RemoveAll(dest)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrPermission) {
		return err
	}

	// First handle read-only files/directories owned by the current user.
	_ = filepath.WalkDir(dest, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			_ = os.Chmod(p, 0o700)
			return nil
		}
		if d.IsDir() {
			_ = os.Chmod(p, 0o700)
		} else {
			_ = os.Chmod(p, 0o600)
		}
		return nil
	})
	if retryErr := os.RemoveAll(dest); retryErr == nil {
		return nil
	}

	// Container-owned files (e.g. UID 0/1000 or Podman subuid) require runtime-assisted cleanup.
	rt, bin, rtErr := ResolveRuntime()
	if rtErr != nil {
		return fmt.Errorf("remove %s: %w", dest, err)
	}
	if rt == RuntimePodman {
		if _, unshareErr := runtimeOutput(ctx, bin, "unshare", "rm", "-rf", dest); unshareErr == nil {
			if _, statErr := os.Stat(dest); errors.Is(statErr, os.ErrNotExist) {
				return nil
			}
		}
	}

	helperImage := pickCleanupImage(ctx, bin)
	_, runErr := runtimeOutput(
		ctx, bin, "run", "--rm",
		"-v", dest+":/target",
		"--entrypoint", "sh",
		helperImage,
		"-c", "rm -rf /target/* /target/.[!.]* /target/..?* 2>/dev/null || true",
	)
	if runErr != nil {
		return fmt.Errorf("remove %s (permission denied; container cleanup failed: %v): %w", dest, runErr, err)
	}
	return os.RemoveAll(dest)
}

func pickCleanupImage(ctx context.Context, bin string) string {
	out, err := runtimeOutput(ctx, bin, "image", "ls", "--format", "{{.Repository}}:{{.Tag}}")
	if err == nil {
		var fallback string
		for line := range strings.SplitSeq(out, "\n") {
			img := strings.TrimSpace(line)
			if img == "" || strings.Contains(img, "<none>") {
				continue
			}
			if strings.HasPrefix(img, "itzg/minecraft-server:") ||
				strings.HasPrefix(img, "alpine:") ||
				strings.HasPrefix(img, "busybox:") {
				return img
			}
			if fallback == "" {
				fallback = img
			}
		}
		if fallback != "" {
			return fallback
		}
	}
	return "alpine:latest"
}

// ContainerStates returns live Docker container state keyed by instance name.
func (w Workspace) ContainerStates(ctx context.Context) (map[string]ContainerInfo, error) {
	prefix := w.serverPrefix()
	out, err := dockerOutput(ctx, "ps", "-a",
		"--filter", "name="+prefix,
		"--format", "{{.Names}}\t{{.State}}\t{{.Status}}\t{{.Labels}}",
	)
	if err != nil {
		return nil, err
	}
	return ParseContainerStates(out, prefix), nil
}

// ParseContainerStates parses tab-separated `docker ps` lines matching prefix.
func ParseContainerStates(raw, prefix string) map[string]ContainerInfo {
	states := make(map[string]ContainerInfo)
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 4)
		if len(fields) < 4 {
			continue
		}
		name, ok := strings.CutPrefix(fields[0], prefix)
		if !ok || name == "" || !catalog.NameValid(name) {
			continue
		}
		var route string
		for _, pair := range strings.Split(fields[3], ",") {
			if value, found := strings.CutPrefix(pair, "mc-router.host="); found {
				route = strings.TrimSpace(value)
				break
			}
		}
		health := ""
		if m := dockerHealthRe.FindStringSubmatch(fields[2]); m != nil {
			health = m[1]
		}
		states[name] = ContainerInfo{
			State:  fields[1],
			Health: health,
			Status: fields[2],
			Route:  route,
		}
	}
	return states
}

// ContainerStats returns live CPU/memory metrics for running workspace servers.
func (w Workspace) ContainerStats(ctx context.Context) (map[string]ResourceStats, error) {
	prefix := w.serverPrefix()
	out, err := dockerOutput(ctx, "stats", "--no-stream",
		"--format", "{{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}",
	)
	if err != nil {
		return nil, err
	}
	stats := make(map[string]ResourceStats)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 4)
		if len(fields) < 4 {
			continue
		}
		name, ok := strings.CutPrefix(fields[0], prefix)
		if !ok || name == "" {
			continue
		}
		var rs ResourceStats
		if cpu, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(fields[1]), "%"), 64); err == nil {
			rs.CPUPerc = &cpu
		}
		if used, limit, ok := strings.Cut(fields[2], "/"); ok {
			rs.MemUsed = strings.TrimSpace(used)
			rs.MemLimit = strings.TrimSpace(limit)
		}
		if mem, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(fields[3]), "%"), 64); err == nil {
			rs.MemPerc = &mem
		}
		stats[name] = rs
	}
	return stats, nil
}

// LogsTail returns the last N lines of a server container's logs with ANSI codes stripped.
func (w Workspace) LogsTail(ctx context.Context, name string, tail int) (string, error) {
	if _, _, err := w.readServer(name); err != nil {
		return "", err
	}
	if tail < 1 {
		tail = 300
	}
	if tail > 5000 {
		tail = 5000
	}
	_, bin, err := ResolveRuntime()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, bin, "logs", "--tail", strconv.Itoa(tail), w.project(name))
	raw, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker logs %s: %w: %s", name, err, strings.TrimSpace(string(raw)))
	}
	return StripANSI(string(raw)), nil
}

// FollowContainerLogs streams `docker logs --follow` lines for one server until ctx is cancelled.
func (w Workspace) FollowContainerLogs(ctx context.Context, name string, tail int, onLine func(string)) error {
	if _, _, err := w.readServer(name); err != nil {
		return err
	}
	if tail < 0 {
		tail = 0
	}
	_, bin, err := ResolveRuntime()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, "logs", "--tail", strconv.Itoa(tail), "--follow", w.project(name))
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	pump := func(r io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			if ctx.Err() != nil {
				return
			}
			line := StripANSI(sc.Text())
			mu.Lock()
			onLine(line)
			mu.Unlock()
		}
	}
	wg.Add(2)
	go pump(stdout)
	go pump(stderr)
	wg.Wait()

	if waitErr := cmd.Wait(); ctx.Err() == nil && waitErr != nil && !errors.Is(waitErr, context.Canceled) {
		return waitErr
	}
	return nil
}

// Rcon executes one command inside a running server container via rcon-cli.
func (w Workspace) Rcon(ctx context.Context, name, command string) (string, error) {
	if _, _, err := w.readServer(name); err != nil {
		return "", err
	}
	command = strings.TrimSpace(command)
	if command == "" {
		return "", errors.New("rcon command cannot be empty")
	}
	_, bin, err := ResolveRuntime()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, bin, "exec", w.project(name), "rcon-cli", command)
	raw, err := cmd.CombinedOutput()
	out := strings.TrimSpace(StripANSI(string(raw)))
	if err != nil {
		if out != "" {
			return out, fmt.Errorf("rcon %s: %w", name, err)
		}
		return "", fmt.Errorf("rcon %s: %w", name, err)
	}
	return out, nil
}

// Backup archives a server's data directory into a timestamped .tar.gz with a .sha256 checksum.
func (w Workspace) Backup(ctx context.Context, name string, out io.Writer) (BackupInfo, error) {
	dir, _, err := w.readServer(name)
	if err != nil {
		return BackupInfo{}, err
	}
	unlock, err := w.lock()
	if err != nil {
		return BackupInfo{}, err
	}
	defer unlock()

	dataDir := filepath.Join(dir, "data")
	backupsDir := filepath.Join(dir, "backups")
	if err := os.MkdirAll(backupsDir, 0o700); err != nil {
		return BackupInfo{}, err
	}

	filename := fmt.Sprintf("%s-%s.tar.gz", name, time.Now().UTC().Format("20060102-150405"))
	destPath := filepath.Join(backupsDir, filename)
	tmpPath := destPath + ".tmp"
	defer os.Remove(tmpPath)

	file, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return BackupInfo{}, err
	}
	hasher := sha256.New()
	gz := gzip.NewWriter(io.MultiWriter(file, hasher))
	tw := tar.NewWriter(gz)

	walkErr := filepath.WalkDir(dataDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rel, err := filepath.Rel(dataDir, path)
		if err != nil || rel == "." {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return nil
		}
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		src, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, src)
		closeErr := src.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	closeTarErr := tw.Close()
	closeGzErr := gz.Close()
	closeFileErr := file.Close()
	if walkErr != nil {
		return BackupInfo{}, walkErr
	}
	if closeTarErr != nil {
		return BackupInfo{}, closeTarErr
	}
	if closeGzErr != nil {
		return BackupInfo{}, closeGzErr
	}
	if closeFileErr != nil {
		return BackupInfo{}, closeFileErr
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		return BackupInfo{}, err
	}
	sum := hex.EncodeToString(hasher.Sum(nil))
	if err := os.WriteFile(destPath+".sha256", []byte(sum+"  "+filename+"\n"), 0o600); err != nil {
		return BackupInfo{}, err
	}
	st, err := os.Stat(destPath)
	if err != nil {
		return BackupInfo{}, err
	}
	if out != nil {
		fmt.Fprintf(out, "Created backup %s (%d bytes).\n", filename, st.Size())
	}
	return BackupInfo{
		File:        filename,
		Path:        destPath,
		SizeBytes:   st.Size(),
		Modified:    st.ModTime().UTC(),
		HasChecksum: true,
	}, nil
}

// ListBackups lists .tar.gz archives in a server's backups directory, newest first.
func (w Workspace) ListBackups(name string) ([]BackupInfo, error) {
	dir, _, err := w.readServer(name)
	if err != nil {
		return nil, err
	}
	backupsDir := filepath.Join(dir, "backups")
	entries, err := os.ReadDir(backupsDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []BackupInfo
	for _, entry := range entries {
		if entry.IsDir() || !backupNameRe.MatchString(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		fullPath := filepath.Join(backupsDir, entry.Name())
		_, sumErr := os.Stat(fullPath + ".sha256")
		out = append(out, BackupInfo{
			File:        entry.Name(),
			Path:        fullPath,
			SizeBytes:   info.Size(),
			Modified:    info.ModTime().UTC(),
			HasChecksum: sumErr == nil,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	return out, nil
}

// BackupFilePath validates a backup archive filename and returns its absolute path.
func (w Workspace) BackupFilePath(name, file string) (string, error) {
	dir, _, err := w.readServer(name)
	if err != nil {
		return "", err
	}
	if !backupNameRe.MatchString(file) {
		return "", fmt.Errorf("invalid backup filename %q", file)
	}
	fullPath := filepath.Join(dir, "backups", file)
	info, err := os.Stat(fullPath)
	if err != nil || !info.Mode().IsRegular() {
		return "", os.ErrNotExist
	}
	return fullPath, nil
}

// ServerDataSize returns the total size in bytes of regular files in a server's data directory.
func (w Workspace) ServerDataSize(name string) (int64, error) {
	dir, _, err := w.readServer(name)
	if err != nil {
		return 0, err
	}
	dataDir := filepath.Join(dir, "data")
	var total int64
	err = filepath.WalkDir(dataDir, func(_ string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, os.ErrNotExist) {
				return nil
			}
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	return total, err
}

// VerifyBackupChecksum checks a backup archive against its .sha256 sidecar file.
// It returns ChecksumMissing with a nil error when no sidecar file exists, and
// ChecksumMismatch with a descriptive error when the digest does not match.
func (w Workspace) VerifyBackupChecksum(name, file string) (ChecksumStatus, error) {
	archivePath, err := w.BackupFilePath(name, file)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(archivePath + ".sha256")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ChecksumMissing, nil
		}
		return "", fmt.Errorf("read checksum file for %s: %w", file, err)
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return ChecksumMismatch, fmt.Errorf("backup %s checksum file is empty", file)
	}
	expected := strings.ToLower(fields[0])

	f, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hash backup %s: %w", file, err)
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expected {
		return ChecksumMismatch, fmt.Errorf("backup %s checksum mismatch (expected %s, got %s)", file, expected, actual)
	}
	return ChecksumValid, nil
}

// FormatBytes formats a byte count as a human-readable IEC size (B, KiB, MiB, GiB).
func FormatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit && exp < 3; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGT"[exp])
}

// RestoreBackup extracts a verified .tar.gz archive into the server's data directory.
func (w Workspace) RestoreBackup(ctx context.Context, name, file string, out io.Writer) error {
	archivePath, err := w.BackupFilePath(name, file)
	if err != nil {
		return err
	}
	if _, err := w.VerifyBackupChecksum(name, file); err != nil {
		return err
	}
	dir, _, err := w.readServer(name)
	if err != nil {
		return err
	}
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()

	if states, err := w.ContainerStates(ctx); err == nil {
		if st, ok := states[name]; ok && (st.State == "running" || st.State == "restarting") {
			return fmt.Errorf("server %s is running; stop it before restoring a backup", name)
		}
	}

	src, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer src.Close()
	gz, err := gzip.NewReader(src)
	if err != nil {
		return fmt.Errorf("open gzip backup %s: %w", file, err)
	}
	defer gz.Close()

	dataDir := filepath.Join(dir, "data")
	staging, err := os.MkdirTemp(dir, ".restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	tr := tar.NewReader(gz)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("read tar entry: %w", err)
		}
		clean := filepath.Clean(filepath.FromSlash(header.Name))
		if clean == "." || !filepath.IsLocal(clean) {
			return fmt.Errorf("unsafe path in backup archive: %q", header.Name)
		}
		target := filepath.Join(staging, clean)
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			dst, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(dst, tr)
			closeErr := dst.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}

	oldData := filepath.Join(dir, ".data-prev")
	_ = os.RemoveAll(oldData)
	if _, err := os.Stat(dataDir); err == nil {
		if err := os.Rename(dataDir, oldData); err != nil {
			return err
		}
	}
	if err := os.Rename(staging, dataDir); err != nil {
		_ = os.Rename(oldData, dataDir)
		return err
	}
	_ = os.RemoveAll(oldData)
	if out != nil {
		fmt.Fprintf(out, "Restored backup %s into %s.\n", file, name)
	}
	return nil
}

// StripANSI removes ANSI escape sequences from terminal/container output.
func StripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}
