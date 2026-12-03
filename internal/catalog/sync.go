package catalog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const releaseBaseURL = "https://github.com/d0whc3r/minecraft-servers/releases"

// Sync downloads and verifies the latest published official catalog before
// replacing the cached catalog. Local profiles and installed servers are separate.
func Sync(ctx context.Context, workspace string) (string, error) {
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 10 {
			return errors.New("catalog download denied an insecure or looping redirect")
		}
		return nil
	}}
	return syncCatalog(ctx, client, releaseBaseURL, workspace)
}

func syncCatalog(ctx context.Context, client *http.Client, releaseBase, workspace string) (string, error) {
	pointer, err := download(ctx, client, releaseBase+"/latest/download/mcservers-version.txt", 256)
	if err != nil {
		return "", fmt.Errorf("fetch latest catalog release: %w", err)
	}
	tag := strings.TrimSpace(string(pointer))
	if !releaseTagPattern.MatchString(tag) {
		return "", fmt.Errorf("invalid release tag %q", tag)
	}
	assetBase := releaseBase + "/download/" + tag + "/"
	manifest, err := download(ctx, client, assetBase+"SHA256SUMS", 64*1024)
	if err != nil {
		return "", fmt.Errorf("fetch %s release checksums: %w", tag, err)
	}
	digest, err := catalogDigest(manifest)
	if err != nil {
		return "", err
	}

	raw, err := download(ctx, client, assetBase+bundleAsset, maxBundleBytes)
	if err != nil {
		return "", fmt.Errorf("fetch %s catalog: %w", tag, err)
	}
	if sha256.Sum256(raw) != digest {
		return "", fmt.Errorf("checksum mismatch for %s catalog", tag)
	}
	verified, err := decodeBundle(raw)
	if err != nil {
		return "", err
	}
	if verified.Revision != tag {
		return "", fmt.Errorf("catalog revision %q differs from release tag %q", verified.Revision, tag)
	}
	if err := replaceCache(cachePath(workspace), raw); err != nil {
		return "", fmt.Errorf("store %s catalog: %w", tag, err)
	}
	return tag, nil
}

func download(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	return readBounded(resp.Body, limit)
}

func catalogDigest(manifest []byte) ([sha256.Size]byte, error) {
	var decoded [sha256.Size]byte
	found := false
	for line := range strings.SplitSeq(string(manifest), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != bundleAsset {
			continue
		}
		if found || len(fields[0]) != hex.EncodedLen(len(decoded)) {
			return decoded, fmt.Errorf("invalid checksum entry for %s", bundleAsset)
		}
		if _, err := hex.Decode(decoded[:], []byte(fields[0])); err != nil {
			return decoded, fmt.Errorf("decode %s checksum: %w", bundleAsset, err)
		}
		found = true
	}
	if !found {
		return decoded, fmt.Errorf("missing checksum for %s", bundleAsset)
	}
	return decoded, nil
}

func replaceCache(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".catalog-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(content)
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
