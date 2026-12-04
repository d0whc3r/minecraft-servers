// Package panelapi exposes the standalone workspace management HTTP API for
// remote or GitHub Pages-hosted panel UIs.
package panelapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
	"github.com/d0whc3r/minecraft-servers/internal/standalone"
)

// DefaultCORSOrigin is the GitHub Pages origin of this repository.
const DefaultCORSOrigin = "https://d0whc3r.github.io"

// Config configures the management API HTTP handler.
type Config struct {
	Workspace      standalone.Workspace
	Version        string
	Token          string
	AllowedOrigins []string
	// Test overrides for Docker inspection/streaming and timers so unit tests run without a daemon.
	statesFn          func(context.Context) (map[string]standalone.ContainerInfo, error)
	statsFn           func(context.Context) (map[string]standalone.ResourceStats, error)
	followLogsFn      func(context.Context, string, int, func(string)) error
	keepAliveInterval time.Duration
}

const (
	defaultSSEKeepAlive = 25 * time.Second
	loginRateWindow     = 5 * time.Minute
	loginMaxFailures    = 5
)

type loginRateLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
}

func newLoginRateLimiter() *loginRateLimiter {
	return &loginRateLimiter{attempts: make(map[string][]time.Time)}
}

func (l *loginRateLimiter) pruneLocked(ip string, now time.Time) []time.Time {
	cutoff := now.Add(-loginRateWindow)
	prev := l.attempts[ip]
	kept := prev[:0]
	for _, ts := range prev {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) == 0 {
		delete(l.attempts, ip)
		return nil
	}
	l.attempts[ip] = kept
	return kept
}

func (l *loginRateLimiter) isLimited(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.pruneLocked(ip, now)) >= loginMaxFailures
}

func (l *loginRateLimiter) recordFailure(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	kept := l.pruneLocked(ip, now)
	l.attempts[ip] = append(kept, now)
}

func (l *loginRateLimiter) clear(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, ip)
}

func requestClientIP(r *http.Request) string {
	if cfIP := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cfIP != "" {
		return cfIP
	}
	if host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); err == nil && host != "" {
		return host
	}
	if addr := strings.TrimSpace(r.RemoteAddr); addr != "" {
		return addr
	}
	return "unknown"
}

// GenerateToken returns a 32-byte random hex Bearer token.
func GenerateToken() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate API token: %w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}

// Server serves the /api/* endpoints with CORS, Private Network Access, and Bearer auth.
type Server struct {
	cfg          Config
	mux          *http.ServeMux
	loginLimiter *loginRateLimiter
}

// New constructs a Server for cfg.
func New(cfg Config) (*Server, error) {
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("API token must not be empty")
	}
	if len(cfg.AllowedOrigins) == 0 {
		cfg.AllowedOrigins = []string{DefaultCORSOrigin}
	}
	if cfg.keepAliveInterval <= 0 {
		cfg.keepAliveInterval = defaultSSEKeepAlive
	}
	s := &Server{
		cfg:          cfg,
		mux:          http.NewServeMux(),
		loginLimiter: newLoginRateLimiter(),
	}
	s.registerRoutes()
	return s, nil
}

// ServeHTTP applies CORS + Private Network Access headers before routing.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && s.originAllowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Add("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Mcpanel")
		w.Header().Set("Access-Control-Max-Age", "600")
		if strings.EqualFold(r.Header.Get("Access-Control-Request-Private-Network"), "true") {
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
		}
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) originAllowed(origin string) bool {
	if isLoopbackOrigin(origin) {
		return true
	}
	for _, allowed := range s.cfg.AllowedOrigins {
		allowed = strings.TrimSpace(allowed)
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

// isLoopbackOrigin accepts a panel served from this machine on any port, such
// as pnpm dev or a local static build. Every request still needs the token.
func isLoopbackOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	if host := u.Hostname(); host == "localhost" {
		return true
	} else if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/auth/me", s.handleAuthMe)
	s.mux.HandleFunc("POST /api/auth/login", s.handleAuthLogin)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleAuthLogout)

	s.mux.HandleFunc("GET /api/status", s.requireAuth(s.handleStatus))
	s.mux.HandleFunc("GET /api/system", s.requireAuth(s.handleSystem))
	s.mux.HandleFunc("GET /api/servers", s.requireAuth(s.handleServersList))
	s.mux.HandleFunc("POST /api/servers", s.requireAuth(s.handleServersCreate))
	s.mux.HandleFunc("DELETE /api/servers/{server}", s.requireAuth(s.handleServersDelete))
	s.mux.HandleFunc("POST /api/action/{server}/{action}", s.requireAuth(s.handleAction))
	s.mux.HandleFunc("GET /api/backups/{server}", s.requireAuth(s.handleBackupsList))
	s.mux.HandleFunc("GET /api/backups/{server}/file", s.requireAuth(s.handleBackupsFile))
	s.mux.HandleFunc("POST /api/backups/{server}/restore", s.requireAuth(s.handleBackupsRestore))
	s.mux.HandleFunc("GET /api/config/{server}", s.requireAuth(s.handleConfig))
	s.mux.HandleFunc("GET /api/logs/{server}/tail", s.requireAuth(s.handleLogsTail))
	s.mux.HandleFunc("GET /api/logs/{server}/stream", s.requireAuth(s.handleLogsStream))
	s.mux.HandleFunc("POST /api/rcon/{server}", s.requireAuth(s.handleRcon))
}

func (s *Server) isAuthed(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.Token)) == 1
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.isAuthed(r) {
			writeError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	if s.isAuthed(r) {
		writeJSON(w, http.StatusOK, map[string]any{
			"authed":     true,
			"user":       "admin",
			"publicView": false,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authed":     false,
		"user":       nil,
		"publicView": false,
	})
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	ip := requestClientIP(r)
	now := time.Now()
	if s.loginLimiter.isLimited(ip, now) {
		writeError(w, http.StatusTooManyRequests, "Too many failed attempts; try again in a few minutes")
		return
	}
	var body struct {
		User     string `json:"user"`
		Password string `json:"password"`
		Token    string `json:"token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	candidate := body.Token
	if candidate == "" {
		candidate = body.Password
	}
	if candidate == "" || subtle.ConstantTimeCompare([]byte(candidate), []byte(s.cfg.Token)) != 1 {
		s.loginLimiter.recordFailure(ip, now)
		writeError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	s.loginLimiter.clear(ip)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"user":       "admin",
		"publicView": false,
		"token":      s.cfg.Token,
	})
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"publicView": false,
	})
}

func (s *Server) containerStates(ctx context.Context) map[string]standalone.ContainerInfo {
	var (
		states map[string]standalone.ContainerInfo
		err    error
	)
	if s.cfg.statesFn != nil {
		states, err = s.cfg.statesFn(ctx)
	} else {
		states, err = s.cfg.Workspace.ContainerStates(ctx)
	}
	if err != nil || states == nil {
		return map[string]standalone.ContainerInfo{}
	}
	return states
}

func (s *Server) containerStats(ctx context.Context) map[string]standalone.ResourceStats {
	var (
		stats map[string]standalone.ResourceStats
		err   error
	)
	if s.cfg.statsFn != nil {
		stats, err = s.cfg.statsFn(ctx)
	} else {
		stats, err = s.cfg.Workspace.ContainerStats(ctx)
	}
	if err != nil || stats == nil {
		return map[string]standalone.ResourceStats{}
	}
	return stats
}

type serverStatusDTO struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Platform    string   `json:"platform"`
	MCVersion   string   `json:"mcVersion"`
	Memory      string   `json:"memory"`
	Connect     string   `json:"connect"`
	RconPort    *int     `json:"rconPort"`
	MaxPlayers  int      `json:"maxPlayers"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	ModURL      *string  `json:"modUrl"`
	Custom      bool     `json:"custom"`
	State       string   `json:"state"`
	StatusText  string   `json:"statusText"`
	Health      *string  `json:"health"`
	UptimeSec   *int64   `json:"uptimeSec"`
	Players     any      `json:"players"`
	PingMs      *int64   `json:"pingMs"`
	MOTD        *string  `json:"motd"`
	Favicon     *string  `json:"favicon"`
	VersionName *string  `json:"versionName"`
	CPUPerc     *float64 `json:"cpuPerc"`
	MemUsed     *string  `json:"memUsed"`
	MemLimit    *string  `json:"memLimit"`
	MemPerc     *float64 `json:"memPerc"`
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	instances, err := s.cfg.Workspace.ListInstances()
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list servers: %v", err))
		return
	}
	states := s.containerStates(r.Context())
	stats := s.containerStats(r.Context())

	servers := make([]serverStatusDTO, 0, len(instances))
	var running, stopped, unhealthy int

	for _, inst := range instances {
		ci, exists := states[inst.Name]
		state := mapServerState(ci, exists)
		switch state {
		case "running", "starting":
			running++
		case "unhealthy":
			unhealthy++
		default:
			stopped++
		}

		var rconPort *int
		if p, err := strconv.Atoi(inst.RconPort); err == nil && p > 0 {
			rconPort = &p
		}
		var health *string
		if ci.Health != "" {
			h := ci.Health
			health = &h
		}
		var motd *string
		if inst.MOTD != "" {
			m := inst.MOTD
			motd = &m
		}
		rs := stats[inst.Name]
		var memUsed, memLimit *string
		if rs.MemUsed != "" {
			u := rs.MemUsed
			memUsed = &u
		}
		if rs.MemLimit != "" {
			l := rs.MemLimit
			memLimit = &l
		}
		statusText := ci.Status
		if statusText == "" {
			statusText = "Not created"
		}
		connect := inst.Route
		if ci.Route != "" {
			connect = ci.Route
		}
		tags := collectServerTags(inst.Env["TAGS"], inst.ProfileID)
		servers = append(servers, serverStatusDTO{
			Name:        inst.Name,
			Title:       prettifyServerName(inst.Name),
			Platform:    detectPlatform(inst.Env, inst.Type),
			MCVersion:   inst.Version,
			Memory:      inst.Memory,
			Connect:     connect,
			RconPort:    rconPort,
			MaxPlayers:  inst.MaxPlayers,
			Description: inst.MOTD,
			Tags:        tags,
			ModURL:      resolveModpackURL(inst.Env),
			Custom:      true,
			State:       state,
			StatusText:  statusText,
			Health:      health,
			MOTD:        motd,
			CPUPerc:     rs.CPUPerc,
			MemUsed:     memUsed,
			MemLimit:    memLimit,
			MemPerc:     rs.MemPerc,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"now":    time.Now().UnixMilli(),
		"cached": false,
		"router": map[string]any{
			"domain": s.cfg.Workspace.RouteDomain(),
			"port":   s.cfg.Workspace.Port(),
		},
		"servers": servers,
		"summary": map[string]int{
			"total":         len(servers),
			"running":       running,
			"stopped":       stopped,
			"unhealthy":     unhealthy,
			"playersOnline": 0,
			"playersMax":    0,
		},
	})
}

func detectPlatform(env map[string]string, rawType string) string {
	if strings.TrimSpace(env["MODRINTH_MODPACK"]) != "" {
		return "Modrinth"
	}
	upper := strings.ToUpper(strings.TrimSpace(rawType))
	if strings.TrimSpace(env["AUTO_CURSEFORGE"]) != "" || strings.Contains(upper, "CURSEFORGE") {
		return "CurseForge"
	}
	switch {
	case strings.Contains(upper, "PAPER"):
		return "Paper"
	case strings.Contains(upper, "FABRIC"):
		return "Fabric"
	case strings.Contains(upper, "VANILLA"):
		return "Vanilla"
	case strings.Contains(upper, "SPIGOT"):
		return "Spigot"
	case strings.Contains(upper, "NEOFORGE"):
		return "NeoForge"
	case strings.Contains(upper, "FORGE"):
		return "Forge"
	case upper == "":
		return "Unknown"
	default:
		return upper[:1] + strings.ToLower(upper[1:])
	}
}

func prettifyServerName(name string) string {
	parts := strings.Split(name, "-")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}

func resolveModpackURL(env map[string]string) *string {
	asURL := func(val, base string) *string {
		v := strings.TrimSpace(val)
		if v == "" {
			return nil
		}
		if strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") {
			return &v
		}
		full := base + v
		return &full
	}
	if u := strings.TrimSpace(env["MODPACK_URL"]); strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return &u
	}
	if u := asURL(env["MODRINTH_MODPACK"], "https://modrinth.com/modpack/"); u != nil {
		return u
	}
	if u := strings.TrimSpace(env["CF_PAGE_URL"]); u != "" {
		return &u
	}
	if u := asURL(env["CF_SLUG"], "https://www.curseforge.com/minecraft/modpacks/"); u != nil {
		return u
	}
	if u := asURL(env["AUTO_CURSEFORGE"], "https://www.curseforge.com/minecraft/modpacks/"); u != nil {
		return u
	}
	return nil
}

func collectServerTags(rawTags, profileID string) []string {
	seen := make(map[string]struct{})
	tags := []string{}
	add := func(t string) {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" {
			return
		}
		if _, dup := seen[t]; dup {
			return
		}
		seen[t] = struct{}{}
		tags = append(tags, t)
	}
	for _, field := range strings.FieldsFunc(rawTags, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	}) {
		add(field)
	}
	add(profileID)
	return tags
}

func mapServerState(ci standalone.ContainerInfo, exists bool) string {
	if !exists || ci.State == "" {
		return "missing"
	}
	if ci.Health == "unhealthy" {
		return "unhealthy"
	}
	if ci.Health == "starting" {
		return "starting"
	}
	if ci.State == "running" {
		return "running"
	}
	return "stopped"
}

func (s *Server) handleSystem(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()
	runtimeName := "docker"
	var dockerVer *string
	if rt, bin, err := standalone.ResolveRuntime(); err == nil {
		runtimeName = string(rt)
		verFmt := "{{.Server.Version}}"
		if rt == standalone.RuntimePodman {
			verFmt = "{{.Client.Version}}"
		}
		if out, err := exec.CommandContext(r.Context(), bin, "version", "--format", verFmt).Output(); err == nil {
			v := strings.TrimSpace(string(out))
			if v != "" {
				dockerVer = &v
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"hostname":       hostname,
		"platform":       runtime.GOOS,
		"arch":           runtime.GOARCH,
		"cpuModel":       runtime.GOARCH,
		"cpuCount":       runtime.NumCPU(),
		"loadAvg":        []float64{0, 0, 0},
		"memTotalBytes":  0,
		"memFreeBytes":   0,
		"hostUptimeSec":  0,
		"diskTotalBytes": 0,
		"diskFreeBytes":  0,
		"dockerVersion":  dockerVer,
		"nodeVersion":    "go/" + runtime.Version(),
		"runtime":        runtimeName,
	})
}

func (s *Server) handleServersList(w http.ResponseWriter, _ *http.Request) {
	types := []map[string]any{
		{"id": "VANILLA", "label": "Vanilla", "defaultVersion": "LATEST", "modpackRequired": false},
		{"id": "PAPER", "label": "Paper", "defaultVersion": "LATEST", "modpackRequired": false},
		{"id": "FABRIC", "label": "Fabric", "defaultVersion": "LATEST", "modpackRequired": false},
		{"id": "FORGE", "label": "Forge", "defaultVersion": "1.20.1", "modpackRequired": false},
		{"id": "NEOFORGE", "label": "NeoForge", "defaultVersion": "1.21.1", "modpackRequired": false},
		{"id": "AUTO_CURSEFORGE", "label": "CurseForge Modpack", "defaultVersion": "LATEST", "modpackRequired": true},
		{"id": "MODRINTH", "label": "Modrinth Modpack", "defaultVersion": "LATEST", "modpackRequired": true},
	}
	profiles := []map[string]any{}
	if cat, err := catalog.Open(s.cfg.Workspace.Dir(), s.cfg.Version); err == nil {
		for _, p := range cat.List() {
			env, err := catalog.ParseEnv(p.Env)
			if err != nil {
				continue
			}
			modpack := env["MODRINTH_MODPACK"]
			if modpack == "" {
				modpack = env["CF_PAGE_URL"]
			}
			if modpack == "" {
				modpack = env["CF_SLUG"]
			}
			profiles = append(profiles, map[string]any{
				"selector":   p.Source + ":" + p.ID,
				"id":         p.ID,
				"title":      prettifyServerName(p.ID),
				"source":     p.Source,
				"type":       strings.ToUpper(env["TYPE"]),
				"platform":   detectPlatform(env, env["TYPE"]),
				"version":    env["VERSION"],
				"memory":     env["MEMORY"],
				"modpack":    modpack,
				"modUrl":     resolveModpackURL(env),
				"difficulty": strings.ToLower(env["DIFFICULTY"]),
				"maxPlayers": env["MAX_PLAYERS"],
				"motd":       env["MOTD"],
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"types": types, "profiles": profiles})
}

func (s *Server) handleServersCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name       string `json:"name"`
		Type       string `json:"type"`
		Modpack    string `json:"modpack"`
		Version    string `json:"version"`
		Memory     string `json:"memory"`
		MaxPlayers int    `json:"maxPlayers"`
		Difficulty string `json:"difficulty"`
		MOTD       string `json:"motd"`
		ExtraEnv   string `json:"extraEnv"`
		Profile    string `json:"profile"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if !catalog.NameValid(body.Name) {
		writeError(w, http.StatusBadRequest, "Invalid server name: use lowercase letters, digits, and hyphens")
		return
	}

	var profile catalog.Profile
	if strings.TrimSpace(body.Profile) != "" {
		profiles, err := catalog.Open(s.cfg.Workspace.Dir(), s.cfg.Version)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		profile, err = profiles.Resolve(strings.TrimSpace(body.Profile))
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	} else {
		if strings.TrimSpace(body.Type) == "" {
			writeError(w, http.StatusBadRequest, "Server type is required")
			return
		}
		ver := strings.TrimSpace(body.Version)
		if ver == "" {
			ver = "LATEST"
		}
		mem := strings.TrimSpace(body.Memory)
		if mem == "" {
			mem = "4G"
		}
		var envBuf strings.Builder
		fmt.Fprintf(&envBuf, "TYPE=%s\nVERSION=%s\nMEMORY=%s\n", strings.ToUpper(strings.TrimSpace(body.Type)), ver, mem)
		if body.MaxPlayers > 0 {
			fmt.Fprintf(&envBuf, "MAX_PLAYERS=%d\n", body.MaxPlayers)
		}
		if d := strings.TrimSpace(body.Difficulty); d != "" {
			fmt.Fprintf(&envBuf, "DIFFICULTY=%s\n", d)
		}
		if m := strings.TrimSpace(body.MOTD); m != "" {
			fmt.Fprintf(&envBuf, "MOTD=%s\n", m)
		}
		if mp := strings.TrimSpace(body.Modpack); mp != "" {
			if strings.EqualFold(body.Type, "MODRINTH") {
				fmt.Fprintf(&envBuf, "MODRINTH_MODPACK=%s\n", mp)
			} else {
				fmt.Fprintf(&envBuf, "CF_SLUG=%s\n", mp)
			}
		}
		if extra := strings.TrimSpace(body.ExtraEnv); extra != "" {
			envBuf.WriteString(extra)
			envBuf.WriteByte('\n')
		}
		profile = catalog.Profile{
			ID:       body.Name,
			Source:   "local",
			Revision: "custom",
			Env:      []byte(envBuf.String()),
		}
	}

	if err := s.cfg.Workspace.Create(body.Name, profile); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	inst, err := s.cfg.Workspace.Instance(body.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	rconPort := 25575
	if p, err := strconv.Atoi(inst.RconPort); err == nil && p > 0 {
		rconPort = p
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":       true,
		"name":     inst.Name,
		"rconPort": rconPort,
		"file":     filepath.Join("servers", inst.Name, "profile.env"),
		"connect":  inst.Route,
	})
}

func (s *Server) handleServersDelete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	if !catalog.NameValid(name) {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	if _, err := s.cfg.Workspace.Instance(name); err != nil {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	if err := s.cfg.Workspace.Delete(r.Context(), name); err != nil {
		if strings.Contains(err.Error(), "running") {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"server": name,
		"file":   filepath.Join("servers", name, "profile.env"),
	})
}

func (s *Server) handleAction(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	action := r.PathValue("action")
	if !catalog.NameValid(name) {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	if _, err := s.cfg.Workspace.Instance(name); err != nil {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}

	started := time.Now()
	var buf bytes.Buffer
	var err error
	switch action {
	case "start":
		if st, ok := s.containerStates(r.Context())[name]; ok && st.State == "running" {
			writeError(w, http.StatusConflict, "Server is already running")
			return
		}
		err = s.cfg.Workspace.Start(r.Context(), name, &buf)
	case "stop":
		err = s.cfg.Workspace.Stop(r.Context(), name, &buf)
	case "restart":
		err = s.cfg.Workspace.Restart(r.Context(), name, &buf)
	case "backup":
		_, err = s.cfg.Workspace.Backup(r.Context(), name, &buf)
	default:
		writeError(w, http.StatusBadRequest, "Invalid action; use: start, stop, restart, backup")
		return
	}

	durationMs := time.Since(started).Milliseconds()
	if err != nil {
		status, body := actionFailure(err, strings.TrimSpace(buf.String()))
		body["action"], body["server"], body["durationMs"] = action, name, durationMs
		writeJSON(w, status, body)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"action":     action,
		"server":     name,
		"output":     strings.TrimSpace(buf.String()),
		"durationMs": durationMs,
	})
}

func (s *Server) handleBackupsList(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	if !catalog.NameValid(name) {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	files, err := s.cfg.Workspace.ListBackups(name)
	if err != nil {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	if files == nil {
		files = []standalone.BackupInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"server": name,
		"dir":    filepath.Join(s.cfg.Workspace.Dir(), "servers", name, "backups"),
		"files":  files,
	})
}

func (s *Server) handleBackupsFile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	file := r.URL.Query().Get("name")
	fullPath, err := s.cfg.Workspace.BackupFilePath(name, file)
	if err != nil {
		writeError(w, http.StatusNotFound, "Backup not found")
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", file))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, fullPath)
}

func (s *Server) handleBackupsRestore(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	if !catalog.NameValid(name) {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	var body struct {
		File string `json:"file"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || strings.TrimSpace(body.File) == "" {
		writeError(w, http.StatusBadRequest, "Backup file name is required")
		return
	}
	started := time.Now()
	var buf bytes.Buffer
	if err := s.cfg.Workspace.RestoreBackup(r.Context(), name, body.File, &buf); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, os.ErrNotExist) {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "running") {
			status = http.StatusConflict
		}
		writeJSON(w, status, map[string]any{
			"ok":         false,
			"error":      err.Error(),
			"action":     "restore",
			"server":     name,
			"output":     err.Error(),
			"durationMs": time.Since(started).Milliseconds(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"action":     "restore",
		"server":     name,
		"output":     strings.TrimSpace(buf.String()),
		"durationMs": time.Since(started).Milliseconds(),
	})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	inst, err := s.cfg.Workspace.Instance(name)
	if err != nil {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	masked := make(map[string]string, len(inst.Env))
	for k, v := range inst.Env {
		upper := strings.ToUpper(k)
		if strings.Contains(upper, "PASSWORD") || strings.Contains(upper, "TOKEN") ||
			strings.Contains(upper, "SECRET") || strings.Contains(upper, "API_KEY") {
			masked[k] = "••••••••"
		} else {
			masked[k] = v
		}
	}
	var rconPort *int
	if p, err := strconv.Atoi(inst.RconPort); err == nil && p > 0 {
		rconPort = &p
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"server":      inst.Name,
		"title":       inst.Name,
		"platform":    inst.Type,
		"mcVersion":   inst.Version,
		"memory":      inst.Memory,
		"type":        inst.Type,
		"connect":     inst.Route,
		"rconPort":    rconPort,
		"maxPlayers":  inst.MaxPlayers,
		"description": inst.MOTD,
		"env":         masked,
	})
}

func (s *Server) handleLogsTail(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	if _, err := s.cfg.Workspace.Instance(name); err != nil {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	tail := 300
	if raw := r.URL.Query().Get("tail"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 1 && n <= 5000 {
			tail = n
		}
	}
	text, err := s.cfg.Workspace.LogsTail(r.Context(), name, tail)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(text))
}

func (s *Server) handleLogsStream(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	if _, err := s.cfg.Workspace.Instance(name); err != nil {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	var writeMu sync.Mutex
	sendEvent := func(event, payload string) {
		encoded, _ := json.Marshal(payload)
		writeMu.Lock()
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, encoded)
		flusher.Flush()
		writeMu.Unlock()
	}

	sendEvent("hello", fmt.Sprintf("following logs of %s…", s.cfg.Workspace.ContainerName(name)))

	// Periodic SSE comments keep connections alive through proxies such as Cloudflare (~100s idle timeout).
	stopKeepAlive := make(chan struct{})
	var keepAliveWG sync.WaitGroup
	keepAliveWG.Add(1)
	go func() {
		defer keepAliveWG.Done()
		ticker := time.NewTicker(s.cfg.keepAliveInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				writeMu.Lock()
				_, _ = fmt.Fprint(w, ": ping\n\n")
				flusher.Flush()
				writeMu.Unlock()
			case <-stopKeepAlive:
				return
			case <-r.Context().Done():
				return
			}
		}
	}()

	followFn := s.cfg.followLogsFn
	if followFn == nil {
		followFn = s.cfg.Workspace.FollowContainerLogs
	}
	err := followFn(r.Context(), name, 0, func(line string) {
		if line != "" {
			sendEvent("log", line)
		}
	})
	close(stopKeepAlive)
	keepAliveWG.Wait()
	if err != nil && r.Context().Err() == nil {
		sendEvent("error", fmt.Sprintf("Failed to run docker logs: %v", err))
	}
	sendEvent("end", "stream ended")
}

func (s *Server) handleRcon(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("server")
	inst, err := s.cfg.Workspace.Instance(name)
	if err != nil {
		writeError(w, http.StatusNotFound, "Unknown server")
		return
	}
	if !inst.RconEnable {
		writeError(w, http.StatusConflict, "RCON is disabled for this server")
		return
	}
	var body struct {
		Command string `json:"command"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	cmd := strings.TrimSpace(body.Command)
	if cmd == "" || len(cmd) > 500 || strings.HasPrefix(cmd, "/") {
		writeError(w, http.StatusBadRequest, "Invalid RCON command")
		return
	}
	out, err := s.cfg.Workspace.Rcon(r.Context(), name, cmd)
	if err != nil {
		msg := out
		if msg == "" {
			msg = err.Error()
		}
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":     false,
			"error":  msg,
			"output": msg,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"output": out,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// actionFailure keeps the cause of a failed action in "error" and the command
// output in "output", so the panel can show both: compose output alone often
// ends before the line that explains the failure.
func actionFailure(err error, output string) (int, map[string]any) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, standalone.ErrRequirement):
		status = http.StatusBadRequest
	case errors.Is(err, standalone.ErrConflict):
		status = http.StatusConflict
	}
	return status, map[string]any{"ok": false, "error": err.Error(), "output": output}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
