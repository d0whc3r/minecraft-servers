// Package upgrade downloads, SHA-256 verifies, and installs mcservers releases from GitHub.
package upgrade

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const (
	defaultRepo        = "d0whc3r/minecraft-servers"
	defaultAPIBase     = "https://api.github.com"
	defaultDownloadURL = "https://github.com"
)

var validTagRe = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.]+)?$`)

// Options configures one self-upgrade check and install.
type Options struct {
	CurrentVersion  string
	TargetVersion   string
	Force           bool
	GOOS            string
	GOARCH          string
	ExecutablePath  string
	APIBaseURL      string
	DownloadBaseURL string
	HTTPClient      *http.Client
}

// Result reports the outcome of Run.
type Result struct {
	Tag     string
	Asset   string
	Path    string
	Updated bool
}

// AssetName returns the release asset filename for goos/goarch.
func AssetName(goos, goarch string) string {
	name := fmt.Sprintf("mcservers-%s-%s", goos, goarch)
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// Run resolves the target GitHub release, verifies SHA-256 against SHA256SUMS,
// and atomically replaces the running executable.
func Run(ctx context.Context, opts Options) (Result, error) {
	if opts.GOOS == "" {
		opts.GOOS = runtime.GOOS
	}
	if opts.GOARCH == "" {
		opts.GOARCH = runtime.GOARCH
	}
	if opts.APIBaseURL == "" {
		opts.APIBaseURL = defaultAPIBase
	}
	if opts.DownloadBaseURL == "" {
		opts.DownloadBaseURL = defaultDownloadURL
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Minute}
	}

	tag := strings.TrimSpace(opts.TargetVersion)
	if tag == "" {
		var err error
		tag, err = fetchLatestTag(ctx, client, strings.TrimRight(opts.APIBaseURL, "/"))
		if err != nil {
			return Result{}, err
		}
	}
	if !validTagRe.MatchString(tag) {
		return Result{}, fmt.Errorf("invalid release tag %q", tag)
	}

	asset := AssetName(opts.GOOS, opts.GOARCH)
	if !opts.Force && opts.CurrentVersion != "" && opts.CurrentVersion == tag {
		return Result{Tag: tag, Asset: asset, Updated: false}, nil
	}

	execPath := opts.ExecutablePath
	if execPath == "" {
		rawExec, err := os.Executable()
		if err != nil {
			return Result{}, fmt.Errorf("locate current executable: %w", err)
		}
		resolved, err := filepath.EvalSymlinks(rawExec)
		if err == nil {
			execPath = resolved
		} else {
			execPath = rawExec
		}
	}

	baseDownload := fmt.Sprintf("%s/%s/releases/download/%s", strings.TrimRight(opts.DownloadBaseURL, "/"), defaultRepo, tag)
	sumsRaw, err := fetchBytes(ctx, client, baseDownload+"/SHA256SUMS", 1<<20)
	if err != nil {
		return Result{}, fmt.Errorf("download SHA256SUMS for %s: %w", tag, err)
	}
	expectedHash, err := lookupChecksum(sumsRaw, asset)
	if err != nil {
		return Result{}, fmt.Errorf("resolve checksum for %s in %s: %w", asset, tag, err)
	}

	dir := filepath.Dir(execPath)
	tmp, err := os.CreateTemp(dir, ".mcservers-upgrade-*")
	if err != nil {
		return Result{}, fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	actualHash, err := downloadAndHash(ctx, client, baseDownload+"/"+asset, tmp)
	closeErr := tmp.Close()
	if err != nil {
		return Result{}, fmt.Errorf("download %s: %w", asset, err)
	}
	if closeErr != nil {
		return Result{}, closeErr
	}
	if !strings.EqualFold(actualHash, expectedHash) {
		return Result{}, fmt.Errorf("SHA-256 mismatch for %s: expected %s, got %s", asset, expectedHash, actualHash)
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return Result{}, err
	}
	if err := replaceFile(tmpPath, execPath, opts.GOOS == "windows"); err != nil {
		return Result{}, fmt.Errorf("replace %s: %w", execPath, err)
	}
	return Result{Tag: tag, Asset: asset, Path: execPath, Updated: true}, nil
}

func fetchLatestTag(ctx context.Context, client *http.Client, apiBase string) (string, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", apiBase, defaultRepo)
	raw, err := fetchBytes(ctx, client, url, 1<<20)
	if err != nil {
		return "", fmt.Errorf("fetch latest release from GitHub: %w", err)
	}
	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("parse GitHub release response: %w", err)
	}
	if payload.TagName == "" {
		return "", errors.New("GitHub release response missing tag_name")
	}
	return payload.TagName, nil
}

func fetchBytes(ctx context.Context, client *http.Client, url string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mcservers-cli")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}

func downloadAndHash(ctx context.Context, client *http.Client, url string, dst io.Writer) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "mcservers-cli")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(dst, h), resp.Body); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func lookupChecksum(sums []byte, filename string) (string, error) {
	sc := bufio.NewScanner(strings.NewReader(string(sums)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == filename {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("%s not found in SHA256SUMS", filename)
}

func replaceFile(src, dst string, isWindows bool) error {
	if isWindows {
		old := dst + ".old"
		_ = os.Remove(old)
		if _, err := os.Stat(dst); err == nil {
			if err := os.Rename(dst, old); err != nil {
				return err
			}
		}
		if err := os.Rename(src, dst); err != nil {
			_ = os.Rename(old, dst)
			return err
		}
		_ = os.Remove(old)
		return nil
	}
	return os.Rename(src, dst)
}
