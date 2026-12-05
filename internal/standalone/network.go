package standalone

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

const defaultCloudflareAPIBase = "https://api.cloudflare.com/client/v4"

// NetworkConfig holds the editable routing settings stored in .mcservers/workspace.json.
type NetworkConfig struct {
	BindAddress string
	Port        int
	RouteDomain string
}

// Network returns the workspace's current mc-router network configuration.
func (w Workspace) Network() NetworkConfig {
	return NetworkConfig{
		BindAddress: w.settings.BindAddress,
		Port:        w.settings.Port,
		RouteDomain: w.settings.RouteDomain,
	}
}

// UpdateNetwork validates and persists updated mc-router network settings in workspace.json.
func (w *Workspace) UpdateNetwork(cfg NetworkConfig) error {
	next := w.settings
	next.BindAddress = strings.TrimSpace(cfg.BindAddress)
	next.RouteDomain = strings.ToLower(strings.TrimSpace(cfg.RouteDomain))
	next.Port = cfg.Port
	return w.writeSettings(next)
}

// Tunnel returns the tunnel block of workspace.json.
func (w Workspace) Tunnel() TunnelConfig { return w.settings.Tunnel }

// SaveTunnel validates and persists the tunnel block of workspace.json.
func (w *Workspace) SaveTunnel(cfg TunnelConfig) error {
	token := strings.TrimSpace(cfg.CloudflareTunnelToken)
	if token != "" {
		var err error
		if token, err = ParseCloudflareTunnelToken(token); err != nil {
			return err
		}
	}
	next := w.settings
	next.Tunnel = TunnelConfig{
		Enabled:               cfg.Enabled,
		Provider:              strings.ToLower(strings.TrimSpace(cfg.Provider)),
		Listen:                strings.TrimSpace(cfg.Listen),
		CloudflareTunnelToken: token,
	}
	return w.writeSettings(next)
}

// ParseCloudflareTunnelToken returns the Named Tunnel token in raw: the token
// itself, or the command that the Cloudflare dashboard shows, such as
// "cloudflared tunnel run --token eyJ...". It fails unless the token is base64
// JSON with the account (a), tunnel (t), and secret (s) fields, so a token with
// a missing or extra character fails here and not inside cloudflared.
func ParseCloudflareTunnelToken(raw string) (string, error) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return "", errors.New("the Cloudflare tunnel token is empty")
	}
	token := strings.Trim(fields[len(fields)-1], `"'`)
	var claims struct {
		Account string `json:"a"`
		Tunnel  string `json:"t"`
		Secret  string `json:"s"`
	}
	decoded, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(token, "="))
	if err == nil {
		err = json.Unmarshal(decoded, &claims)
	}
	if err != nil || claims.Account == "" || claims.Tunnel == "" || claims.Secret == "" {
		return "", fmt.Errorf("the Cloudflare tunnel token is not valid (%d characters): copy the whole value after --token in the command that Cloudflare shows", len(token))
	}
	return token, nil
}

// CloudflareDNS returns the cloudflareDns block of workspace.json.
func (w Workspace) CloudflareDNS() CloudflareDNSConfig { return w.settings.CloudflareDNS }

// SaveCloudflareDNS validates and persists the cloudflareDns block of workspace.json.
func (w *Workspace) SaveCloudflareDNS(cfg CloudflareDNSConfig) error {
	next := w.settings
	next.CloudflareDNS = CloudflareDNSConfig{
		Enabled:  cfg.Enabled,
		APIToken: strings.TrimSpace(cfg.APIToken),
		TargetIP: strings.TrimSpace(cfg.TargetIP),
	}
	return w.writeSettings(next)
}

// CloudflareTunnelToken returns the Cloudflare Named Tunnel token from
// CLOUDFLARE_TUNNEL_TOKEN in the environment, then from workspace.json.
func (w Workspace) CloudflareTunnelToken() string {
	if token := strings.TrimSpace(os.Getenv("CLOUDFLARE_TUNNEL_TOKEN")); token != "" {
		return token
	}
	return w.settings.Tunnel.CloudflareTunnelToken
}

// CloudflareDNSAPIToken returns the Cloudflare DNS API token from
// CLOUDFLARE_DNS_API_TOKEN in the environment, then from workspace.json.
func (w Workspace) CloudflareDNSAPIToken() string {
	if token := strings.TrimSpace(os.Getenv("CLOUDFLARE_DNS_API_TOKEN")); token != "" {
		return token
	}
	return w.settings.CloudflareDNS.APIToken
}

func (w *Workspace) writeSettings(next settings) error {
	if err := next.validate(); err != nil {
		return err
	}

	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()

	file := filepath.Join(w.dir, workspaceDir, workspaceConfig)
	if err := writeJSON(file, next); err != nil {
		return fmt.Errorf("write %s: %w", file, err)
	}
	w.settings = next
	return nil
}

// DetectLANIPs returns active non-loopback IPv4 addresses on this host,
// prioritizing RFC1918 private LAN addresses first.
func DetectLANIPs() ([]string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list network interfaces: %w", err)
	}
	var privateIPs []string
	var otherIPs []string
	seen := make(map[string]struct{})

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			v4 := ip.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
				continue
			}
			s := v4.String()
			if _, ok := seen[s]; ok {
				continue
			}
			seen[s] = struct{}{}
			if v4.IsPrivate() {
				privateIPs = append(privateIPs, s)
			} else {
				otherIPs = append(otherIPs, s)
			}
		}
	}
	sort.Strings(privateIPs)
	sort.Strings(otherIPs)
	return append(privateIPs, otherIPs...), nil
}

// NipIODomain builds a wildcard nip.io route domain for an IPv4 address.
func NipIODomain(ip string) (string, error) {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil || parsed.To4() == nil {
		return "", fmt.Errorf("invalid IPv4 address %q for nip.io", ip)
	}
	return parsed.To4().String() + ".nip.io", nil
}

// ServerConfigEdit holds the editable fields of an existing server's profile.env
// (works identically for both official and custom servers).
type ServerConfigEdit struct {
	Name       string
	Source     string
	Type       string
	Version    string
	Memory     string
	MaxPlayers string
	Difficulty string
	MOTD       string
	OnlineMode string
	ExtraEnv   string
}

// ReadServerConfig loads the editable fields of an existing server's profile.env.
func (w Workspace) ReadServerConfig(name string) (ServerConfigEdit, error) {
	inst, err := w.Instance(name)
	if err != nil {
		return ServerConfigEdit{}, err
	}
	maxPlayers := inst.Env["MAX_PLAYERS"]
	if maxPlayers == "" {
		maxPlayers = strconv.Itoa(inst.MaxPlayers)
	}
	onlineMode := inst.Env["ONLINE_MODE"]
	if onlineMode == "" {
		onlineMode = "true"
	}
	return ServerConfigEdit{
		Name:       inst.Name,
		Source:     inst.ProfileSource,
		Type:       inst.Type,
		Version:    inst.Version,
		Memory:     inst.Memory,
		MaxPlayers: maxPlayers,
		Difficulty: inst.Difficulty,
		MOTD:       inst.MOTD,
		OnlineMode: onlineMode,
	}, nil
}

// UpdateServerConfig updates selected keys in servers/<name>/profile.env while
// preserving all other modpack-specific settings and validating the result.
func (w Workspace) UpdateServerConfig(name string, edit ServerConfigEdit) error {
	if !catalog.NameValid(name) {
		return fmt.Errorf("invalid server name %q", name)
	}
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()

	file := filepath.Join(w.dir, "servers", name, profileFile)
	raw, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}

	updates := map[string]string{}
	setIfNonEmpty := func(key, val string) {
		if trimmed := strings.TrimSpace(val); trimmed != "" {
			updates[key] = trimmed
		}
	}
	setIfNonEmpty("VERSION", edit.Version)
	setIfNonEmpty("MEMORY", edit.Memory)
	setIfNonEmpty("MAX_PLAYERS", edit.MaxPlayers)
	setIfNonEmpty("DIFFICULTY", edit.Difficulty)
	setIfNonEmpty("MOTD", edit.MOTD)
	setIfNonEmpty("ONLINE_MODE", edit.OnlineMode)

	if extra := strings.TrimSpace(edit.ExtraEnv); extra != "" {
		parsedExtra, err := catalog.ParseEnv([]byte(extra + "\n"))
		if err != nil {
			return fmt.Errorf("invalid extra env: %w", err)
		}
		for k, v := range parsedExtra {
			updates[k] = v
		}
	}

	if mp, ok := updates["MAX_PLAYERS"]; ok {
		if n, err := strconv.Atoi(mp); err != nil || n < 1 {
			return errors.New("MAX_PLAYERS must be a positive integer")
		}
	}
	if om, ok := updates["ONLINE_MODE"]; ok {
		lower := strings.ToLower(om)
		if lower != "true" && lower != "false" {
			return errors.New("ONLINE_MODE must be true or false")
		}
		updates["ONLINE_MODE"] = lower
	}

	updated := applyEnvUpdates(string(raw), updates)
	if _, err := w.serverValues([]byte(updated)); err != nil {
		return fmt.Errorf("invalid updated profile: %w", err)
	}

	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, []byte(updated), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

func applyEnvUpdates(existing string, updates map[string]string) string {
	lines := strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n")
	applied := make(map[string]bool, len(updates))
	out := make([]string, 0, len(lines)+len(updates))

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			out = append(out, line)
			continue
		}
		key, _, found := strings.Cut(trimmed, "=")
		if !found {
			out = append(out, line)
			continue
		}
		key = strings.TrimSpace(key)
		if newVal, ok := updates[key]; ok {
			out = append(out, formatEnvLine(key, newVal))
			applied[key] = true
			continue
		}
		out = append(out, line)
	}

	// Trim trailing blank lines before appending new keys.
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}

	var extraKeys []string
	for k := range updates {
		if !applied[k] {
			extraKeys = append(extraKeys, k)
		}
	}
	sort.Strings(extraKeys)
	for _, k := range extraKeys {
		out = append(out, formatEnvLine(k, updates[k]))
	}
	return strings.Join(out, "\n") + "\n"
}

func formatEnvLine(key, val string) string {
	if strings.ContainsAny(val, " \t#\"'") {
		escaped := strings.ReplaceAll(val, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		return fmt.Sprintf(`%s="%s"`, key, escaped)
	}
	return key + "=" + val
}

// CloudflareDNSRequest configures DNS-only (grey-cloud) Cloudflare records for mc-router.
type CloudflareDNSRequest struct {
	APIToken    string
	RouteDomain string
	IP          string
	Port        int
	BaseURL     string // optional; defaults to https://api.cloudflare.com/client/v4
	HTTPClient  *http.Client
}

// CloudflareDNSResult summarizes the DNS records synchronized in Cloudflare.
type CloudflareDNSResult struct {
	ZoneName string
	IP       string
	Records  []string
}

type cfAPIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cfZone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type cfDNSRecord struct {
	ID      string         `json:"id,omitempty"`
	Type    string         `json:"type"`
	Name    string         `json:"name"`
	Content string         `json:"content,omitempty"`
	TTL     int            `json:"ttl"`
	Proxied bool           `json:"proxied"`
	Data    map[string]any `json:"data,omitempty"`
}

// DetectPublicIP queries api.ipify.org for the host's public IPv4 address.
func DetectPublicIP(ctx context.Context, client *http.Client) (string, error) {
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.ipify.org", nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("detect public IP: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("detect public IP: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 128))
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(string(body))
	if parsed := net.ParseIP(ip); parsed == nil || parsed.To4() == nil {
		return "", fmt.Errorf("detect public IP: unexpected response %q", ip)
	}
	return ip, nil
}

// SyncCloudflareDNS upserts DNS-only (grey-cloud, proxied=false) A records for
// <routeDomain> and *.<routeDomain>, plus an SRV record when port != 25565.
func SyncCloudflareDNS(ctx context.Context, req CloudflareDNSRequest) (CloudflareDNSResult, error) {
	token := strings.TrimSpace(req.APIToken)
	if token == "" {
		return CloudflareDNSResult{}, errors.New("Cloudflare API token is required (Zone:DNS:Edit)")
	}
	domain := strings.ToLower(strings.TrimSpace(req.RouteDomain))
	if domain == "" || !strings.Contains(domain, ".") {
		return CloudflareDNSResult{}, fmt.Errorf("invalid custom domain %q", req.RouteDomain)
	}
	port := req.Port
	if port == 0 {
		port = defaultPort
	}
	if port < 1 || port > 65535 {
		return CloudflareDNSResult{}, fmt.Errorf("invalid port %d", port)
	}

	client := req.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	ip := strings.TrimSpace(req.IP)
	if ip == "" {
		var err error
		ip, err = DetectPublicIP(ctx, client)
		if err != nil {
			return CloudflareDNSResult{}, err
		}
	} else if parsed := net.ParseIP(ip); parsed == nil || parsed.To4() == nil {
		return CloudflareDNSResult{}, fmt.Errorf("invalid IPv4 address %q", ip)
	}

	baseURL := strings.TrimRight(strings.TrimSpace(req.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultCloudflareAPIBase
	}

	zone, err := findCloudflareZone(ctx, client, baseURL, token, domain)
	if err != nil {
		return CloudflareDNSResult{}, err
	}

	var summary []string
	for _, host := range []string{domain, "*." + domain} {
		action, err := upsertCloudflareRecord(ctx, client, baseURL, token, zone.ID, cfDNSRecord{
			Type:    "A",
			Name:    host,
			Content: ip,
			TTL:     120,
			Proxied: false,
		})
		if err != nil {
			return CloudflareDNSResult{}, fmt.Errorf("sync A record %s: %w", host, err)
		}
		summary = append(summary, fmt.Sprintf("%s A %s -> %s (DNS-only)", action, host, ip))
	}

	if port != defaultPort {
		srvName := "_minecraft._tcp." + domain
		action, err := upsertCloudflareRecord(ctx, client, baseURL, token, zone.ID, cfDNSRecord{
			Type:    "SRV",
			Name:    srvName,
			TTL:     120,
			Proxied: false,
			Data: map[string]any{
				"service":  "_minecraft",
				"proto":    "_tcp",
				"name":     domain,
				"priority": 0,
				"weight":   5,
				"port":     port,
				"target":   domain,
			},
		})
		if err != nil {
			return CloudflareDNSResult{}, fmt.Errorf("sync SRV record %s: %w", srvName, err)
		}
		summary = append(summary, fmt.Sprintf("%s SRV %s -> %s:%d", action, srvName, domain, port))
	}

	return CloudflareDNSResult{
		ZoneName: zone.Name,
		IP:       ip,
		Records:  summary,
	}, nil
}

func findCloudflareZone(ctx context.Context, client *http.Client, baseURL, token, domain string) (cfZone, error) {
	labels := strings.Split(domain, ".")
	for i := 0; i <= len(labels)-2; i++ {
		candidate := strings.Join(labels[i:], ".")
		endpoint := fmt.Sprintf("%s/zones?name=%s&status=active", baseURL, url.QueryEscape(candidate))
		var resp struct {
			Success bool         `json:"success"`
			Errors  []cfAPIError `json:"errors"`
			Result  []cfZone     `json:"result"`
		}
		if err := cfRequest(ctx, client, http.MethodGet, endpoint, token, nil, &resp); err != nil {
			return cfZone{}, err
		}
		if len(resp.Result) > 0 {
			return resp.Result[0], nil
		}
	}
	return cfZone{}, fmt.Errorf("no active Cloudflare zone found for %q (check API token permissions)", domain)
}

func upsertCloudflareRecord(
	ctx context.Context,
	client *http.Client,
	baseURL, token, zoneID string,
	rec cfDNSRecord,
) (string, error) {
	listURL := fmt.Sprintf(
		"%s/zones/%s/dns_records?type=%s&name=%s",
		baseURL,
		url.PathEscape(zoneID),
		url.QueryEscape(rec.Type),
		url.QueryEscape(rec.Name),
	)
	var listResp struct {
		Success bool          `json:"success"`
		Errors  []cfAPIError  `json:"errors"`
		Result  []cfDNSRecord `json:"result"`
	}
	if err := cfRequest(ctx, client, http.MethodGet, listURL, token, nil, &listResp); err != nil {
		return "", err
	}

	var writeResp struct {
		Success bool         `json:"success"`
		Errors  []cfAPIError `json:"errors"`
	}
	if len(listResp.Result) > 0 && listResp.Result[0].ID != "" {
		updateURL := fmt.Sprintf("%s/zones/%s/dns_records/%s", baseURL, url.PathEscape(zoneID), url.PathEscape(listResp.Result[0].ID))
		if err := cfRequest(ctx, client, http.MethodPut, updateURL, token, rec, &writeResp); err != nil {
			return "", err
		}
		return "updated", nil
	}

	createURL := fmt.Sprintf("%s/zones/%s/dns_records", baseURL, url.PathEscape(zoneID))
	if err := cfRequest(ctx, client, http.MethodPost, createURL, token, rec, &writeResp); err != nil {
		return "", err
	}
	return "created", nil
}

func cfRequest(ctx context.Context, client *http.Client, method, endpoint, token string, payload, out any) error {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("cloudflare API %s: %w", method, err)
	}
	defer resp.Body.Close()
	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(rawResp, out); err != nil {
		return fmt.Errorf("cloudflare API HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawResp)))
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("cloudflare API HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawResp)))
	}
	return nil
}
