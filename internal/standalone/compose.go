package standalone

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	minecraftservers "github.com/d0whc3r/minecraft-servers"
	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

// Docker Engine 28 fixed local-network access to ports published on the loopback address.
const minEngineMajor = 28

var (
	// ErrRequirement indicates a user-fixable workspace or profile requirement is unmet.
	ErrRequirement = errors.New("unmet server requirement")
	// ErrConflict indicates another running stack or container conflicts with this action.
	ErrConflict = errors.New("conflicting server stack")
)

// Doctor checks for Docker (Engine/Desktop, OrbStack, Colima, Rancher Desktop) or Podman with Compose.
func Doctor(ctx context.Context) error {
	rt, bin, err := ResolveRuntime()
	if err != nil {
		return err
	}
	if _, err := runtimeOutput(ctx, bin, "compose", "version"); err != nil {
		if rt == RuntimePodman {
			return fmt.Errorf("install podman-compose (or docker-compose for podman compose): %w", err)
		}
		return fmt.Errorf("install Docker Compose: %w", err)
	}
	if rt == RuntimePodman {
		info, err := runtimeOutput(ctx, bin, "info", "--format", "{{.Host.OS}} {{.Host.RemoteSocket.Exists}}")
		if err != nil {
			return fmt.Errorf("start your Podman service/machine and check access: %w", err)
		}
		return validatePodmanInfo(info)
	}
	info, err := runtimeOutput(ctx, bin, "info", "--format", "{{.OSType}} {{.ServerVersion}}")
	if err != nil {
		return fmt.Errorf("start your Docker daemon and check access: %w", err)
	}
	return validateEngine(info)
}

func validateEngine(info string) error {
	fields := strings.Fields(info)
	if len(fields) != 2 {
		return fmt.Errorf("cannot determine Docker server platform and version from %q", info)
	}
	if fields[0] != "linux" {
		return fmt.Errorf("switch Docker from %q containers to Linux containers", fields[0])
	}
	version := fields[1]
	majorPart, _, found := strings.Cut(version, ".")
	major, err := strconv.Atoi(majorPart)
	if !found || err != nil {
		return fmt.Errorf("cannot determine Docker Engine version from %q", version)
	}
	if major < minEngineMajor {
		return fmt.Errorf("loopback port isolation requires Docker Engine %d or newer; found %s", minEngineMajor, version)
	}
	return nil
}

// Start prepares the workspace router and starts an existing instance.
func (w Workspace) Start(ctx context.Context, name string, out io.Writer) error {
	return w.start(ctx, name, out, "up", "-d")
}

// Restart recreates the instance with its saved profile and keeps the bind-mounted data.
func (w Workspace) Restart(ctx context.Context, name string, out io.Writer) error {
	return w.start(ctx, name, out, "up", "-d", "--force-recreate")
}

func (w Workspace) start(ctx context.Context, name string, out io.Writer, args ...string) error {
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()

	env, err := w.serverEnv(name)
	if err != nil {
		return err
	}
	// Under rootless Podman an earlier start can leave data/ unreadable, which
	// hides the local modpack zip until mapRootlessUser gives data/ back.
	requirementErr := w.checkRequirements(name)
	if requirementErr != nil && !errors.Is(requirementErr, fs.ErrPermission) {
		return requirementErr
	}
	if err := Doctor(ctx); err != nil {
		return err
	}
	if err := w.mapRootlessUser(ctx, name, env); err != nil {
		return err
	}
	if requirementErr != nil {
		if err := w.checkRequirements(name); err != nil {
			return err
		}
	}
	if err := w.startRouter(ctx, out); err != nil {
		return err
	}
	if env["MC_ROUTER_DEFAULT"] == "" {
		if err := os.WriteFile(filepath.Join(w.dir, workspaceDir, defaultServer), []byte(name+"\n"), 0o600); err != nil {
			return err
		}
		env["MC_ROUTER_DEFAULT"] = "true"
	}
	if err := w.compose(ctx, minecraftservers.ServerCompose, w.project(name), env, out, args...); err != nil {
		return err
	}

	host := name + "." + w.settings.RouteDomain
	if env["MC_ROUTER_DEFAULT"] == "true" && w.isLoopback() {
		host = w.settings.BindAddress
	}
	fmt.Fprintf(out, "Server started. Connect to %s once Minecraft is ready.\n", net.JoinHostPort(host, strconv.Itoa(w.settings.Port)))
	return nil
}

// imageDefaultID is the UID and GID that itzg/minecraft-server uses when the
// profile and defaults.env set none.
const imageDefaultID = "1000"

// mapRootlessUser maps the server UID and GID to the host user under rootless
// Podman. Without the mapping, the image chowns /data to a subordinate UID, and
// the host user can no longer read the world, the local modpack zip, or the
// backups. The container still starts as root so that the image can chown data
// that an earlier start left with a subordinate owner.
func (w Workspace) mapRootlessUser(ctx context.Context, name string, env map[string]string) error {
	rootless, bin, err := rootlessPodman(ctx)
	if err != nil || !rootless {
		return err
	}
	dir, values, err := w.readServer(name)
	if err != nil {
		return err
	}
	if err := reclaimData(ctx, bin, filepath.Join(dir, "data")); err != nil {
		return err
	}
	merged, err := w.mergedEnv(values)
	if err != nil {
		return err
	}
	mode, err := keepIDMode(merged["UID"], merged["GID"])
	if err != nil {
		return err
	}
	env["MC_USERNS_MODE"] = mode
	env["MC_CONTAINER_USER"] = "0:0"
	return nil
}

// rootlessPodman reports whether the container runtime is rootless Podman, and
// returns the runtime binary.
func rootlessPodman(ctx context.Context) (bool, string, error) {
	rt, bin, err := ResolveRuntime()
	if err != nil || rt != RuntimePodman {
		return false, bin, err
	}
	rootless, err := runtimeOutput(ctx, bin, "info", "--format", "{{.Host.Security.Rootless}}")
	if err != nil {
		return false, bin, fmt.Errorf("check whether Podman runs rootless: %w", err)
	}
	return rootless == "true", bin, nil
}

// reclaimData gives the host user back a data directory that a start without
// the keep-id mapping chowned to a subordinate UID. Inside `podman unshare`
// the host user is root, so chown 0:0 makes the host user the owner again.
func reclaimData(ctx context.Context, bin, data string) error {
	if _, err := os.ReadDir(data); !errors.Is(err, fs.ErrPermission) {
		return nil
	}
	if _, err := runtimeOutput(ctx, bin, "unshare", "chown", "-R", "0:0", data); err != nil {
		return fmt.Errorf("give %s back to the host user: %w", data, err)
	}
	return nil
}

// keepIDMode returns the Podman user namespace mode that maps the host user to
// the server UID and GID.
func keepIDMode(uid, gid string) (string, error) {
	ids := []string{cmp.Or(uid, imageDefaultID), cmp.Or(gid, imageDefaultID)}
	for i, key := range []string{"UID", "GID"} {
		if n, err := strconv.Atoi(ids[i]); err != nil || n < 0 {
			return "", fmt.Errorf("%w: %s must be a non-negative number, got %q", ErrRequirement, key, ids[i])
		}
	}
	return "keep-id:uid=" + ids[0] + ",gid=" + ids[1], nil
}

// Stop stops an existing instance and keeps its containers and data.
func (w Workspace) Stop(ctx context.Context, name string, out io.Writer) error {
	unlock, err := w.lock()
	if err != nil {
		return err
	}
	defer unlock()
	if err := w.serverCompose(ctx, name, out, "stop"); err != nil {
		return err
	}
	running, err := w.runningServers(ctx)
	if err != nil || len(running) > 0 {
		return err
	}
	return w.stopRouter(ctx, out)
}

// Logs follows an instance's combined Minecraft logs.
func (w Workspace) Logs(ctx context.Context, name string, out io.Writer) error {
	return w.serverCompose(ctx, name, out, "logs", "--follow", "--tail", "100")
}

// Status displays the Compose status for one instance, including stopped containers.
func (w Workspace) Status(ctx context.Context, name string, out io.Writer) error {
	return w.serverCompose(ctx, name, out, "ps", "--all")
}

func (w Workspace) serverCompose(ctx context.Context, name string, out io.Writer, args ...string) error {
	env, err := w.serverEnv(name)
	if err != nil {
		return err
	}
	return w.compose(ctx, minecraftservers.ServerCompose, w.project(name), env, out, args...)
}

func (w Workspace) startRouter(ctx context.Context, out io.Writer) error {
	if err := w.checkOtherStacks(ctx); err != nil {
		return err
	}
	running, err := dockerOutput(ctx, "ps", "--quiet", "--filter", routerNameFilter(w.routerProject()))
	if err != nil {
		return err
	}
	if running == "" {
		if err := checkRouterPort(w.settings.BindAddress, w.settings.Port); err != nil {
			return err
		}
	}
	rt, bin, err := ResolveRuntime()
	if err != nil {
		return err
	}
	socket := ResolveSocket(ctx, rt, bin)
	group, err := socketGroup(socket)
	if err != nil {
		return err
	}
	if _, err := dockerOutput(ctx, "network", "inspect", w.settings.Project); err != nil {
		if _, err := dockerOutput(ctx, "network", "create", w.settings.Project); err != nil {
			return err
		}
	}
	if !w.isLoopback() {
		if err := w.checkRunningAuthentication(ctx); err != nil {
			return err
		}
	}
	// Rootless Podman mounts its socket as 0600 for the namespace root, which
	// the non-root mc-router user cannot open. Root in a rootless container is
	// the host user, so this gains no privileges.
	rootless, _, err := rootlessPodman(ctx)
	if err != nil {
		return err
	}
	project := w.routerProject()
	env := map[string]string{
		"MC_NETWORK_NAME":       w.settings.Project,
		"MC_ROUTER_PORT":        strconv.Itoa(w.settings.Port),
		"MC_ROUTER_BIND_PREFIX": bindPrefix(w.settings.BindAddress),
		"MC_ROUTER_API_PORT":    "0",
		"MC_ROUTER_DOCKER_GID":  group,
		"ROUTER_CONTAINER_NAME": project,
		"DOCKER_SOCKET":         socket,
	}
	if rootless {
		env["MC_ROUTER_USER"] = "0:0"
	}
	return w.compose(ctx, minecraftservers.RouterCompose, project, env, out, "up", "-d")
}

// routerNameFilter matches the router container by its exact name: Docker
// reports names with a leading slash and Podman without it.
func routerNameFilter(project string) string {
	return "name=^/?" + project + "$"
}

// checkRouterPort fails before compose runs when another process holds the
// router address, because compose then reports only "address already in use".
func checkRouterPort(bindAddress string, port int) error {
	addr := net.JoinHostPort(bindAddress, strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if errors.Is(err, os.ErrPermission) {
		return nil // a privileged port: let the container runtime bind it
	}
	if err != nil {
		return fmt.Errorf("%w: the router address %s is already in use by another process: "+
			"stop that process (find it with `lsof -iTCP:%d -sTCP:LISTEN` or `ss -ltnp 'sport = :%d'`), "+
			"or change the port in mcservers tui > Network & Routing (.mcservers/workspace.json)",
			ErrConflict, addr, port, port)
	}
	return ln.Close()
}

func (w Workspace) stopRouter(ctx context.Context, out io.Writer) error {
	stopped, err := dockerOutput(ctx, "ps", "--quiet", "--filter", routerNameFilter(w.routerProject()))
	if err != nil || stopped == "" {
		return err
	}
	_, err = dockerOutput(ctx, "stop", w.routerProject())
	if err == nil {
		fmt.Fprintln(out, "Stopped the router after the last server stopped.")
	}
	return err
}

func (w Workspace) runningServers(ctx context.Context) ([]string, error) {
	ids, err := dockerOutput(ctx, "ps", "--quiet", "--filter", "network="+w.settings.Project,
		"--filter", "label=com.docker.compose.service=minecraft-server")
	if err != nil {
		return nil, err
	}
	return strings.Fields(ids), nil
}

func (w Workspace) checkOtherStacks(ctx context.Context) error {
	routers, err := dockerOutput(ctx, "ps", "--format", "{{.Names}}", "--filter", "label=com.docker.compose.service=mc-router")
	if err != nil {
		return err
	}
	for _, router := range strings.Fields(routers) {
		if router != w.routerProject() {
			return fmt.Errorf("%w: another Minecraft router (%s) is running; stop the other stack first", ErrConflict, router)
		}
	}
	backends, err := dockerOutput(ctx, "ps", "--format", "{{.Names}}", "--filter", "label=mc-router.host")
	if err != nil {
		return err
	}
	for _, backend := range strings.Fields(backends) {
		if !strings.HasPrefix(backend, w.serverPrefix()) {
			return fmt.Errorf("%w: another Minecraft backend (%s) advertises routes to Docker; stop the other stack first", ErrConflict, backend)
		}
	}
	return nil
}

func (w Workspace) isLoopback() bool { return net.ParseIP(w.settings.BindAddress).IsLoopback() }

func (w Workspace) checkRunningAuthentication(ctx context.Context) error {
	ids, err := w.runningServers(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		// Print only the authentication setting. Container environment variables also contain secrets.
		const onlineMode = `{{range .Config.Env}}{{if eq (index (split . "=") 0) "ONLINE_MODE"}}{{json .}}{{end}}{{end}}`
		output, err := dockerOutput(ctx, "inspect", "--format", onlineMode, id)
		if err != nil {
			return err
		}
		var entry string
		if err := json.Unmarshal([]byte(output), &entry); err != nil || !strings.EqualFold(entry, "ONLINE_MODE=true") {
			return fmt.Errorf("container %s is running without ONLINE_MODE=true; stop it before publishing the router", id)
		}
	}
	return nil
}

// Defaults returns the values of the workspace defaults.env.
func (w Workspace) Defaults() (map[string]string, error) {
	return w.mergedEnv(nil)
}

func (w Workspace) mergedEnv(serverValues map[string]string) (map[string]string, error) {
	path := w.DefaultsEnvPath()
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s (run mcservers init to create it): %w", path, err)
	}
	merged, err := catalog.ParseEnv(raw)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	for key, value := range serverValues {
		merged[key] = value
	}
	return merged, nil
}

func (w Workspace) checkRequirements(name string) error {
	dir, values, err := w.readServer(name)
	if err != nil {
		return err
	}
	merged, err := w.mergedEnv(values)
	if err != nil {
		return err
	}
	if !strings.EqualFold(merged["EULA"], "true") {
		return fmt.Errorf("%w: the Minecraft EULA must be accepted in %s", ErrRequirement, w.DefaultsEnvPath())
	}
	if !w.isLoopback() && !strings.EqualFold(merged["ONLINE_MODE"], "true") {
		return fmt.Errorf("%w: serving outside loopback requires ONLINE_MODE=true in the instance profile", ErrRequirement)
	}
	for _, key := range []string{"GENERIC_PACK", "CF_MODPACK_ZIP"} {
		if err := checkLocalPack(dir, key, values); err != nil {
			return err
		}
	}
	if strings.EqualFold(values["TYPE"], "AUTO_CURSEFORGE") && merged["CF_API_KEY"] == "" {
		return fmt.Errorf("%w: this profile requires a CurseForge API key: set CF_API_KEY in %s", ErrRequirement, w.DefaultsEnvPath())
	}
	return nil
}

// localPackKinds names what each local pack key holds: GENERIC_PACK takes a
// server pack, while CF_MODPACK_ZIP takes the client zip that CurseForge
// refuses to hand out when the author disables third-party distribution.
var localPackKinds = map[string]string{
	"GENERIC_PACK":   "server pack",
	"CF_MODPACK_ZIP": "client modpack zip",
}

func checkLocalPack(dir, key string, values map[string]string) error {
	value, kind := values[key], localPackKinds[key]
	mount, pack, local := strings.Cut(strings.TrimPrefix(value, "/"), "/")
	if !strings.HasPrefix(value, "/") || !local || (mount != "data" && mount != "mods") {
		return nil
	}
	if !filepath.IsLocal(pack) {
		return fmt.Errorf("%w: %s must refer to a file inside the instance %s directory", ErrRequirement, key, mount)
	}
	path := filepath.Join(dir, mount, filepath.FromSlash(pack))
	info, err := os.Stat(path)
	if err != nil {
		// One short first line for status bars, then one detail per line.
		hint := ""
		if page := packDownloadPage(values); page != "" {
			hint = "\n  download it in a browser from: " + page
		}
		return fmt.Errorf("%w: missing the %s for %s\n  put it at: %s%s\n  cause: %w",
			ErrRequirement, kind, key, path, hint, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: the %s for %s must be a regular file: %s", ErrRequirement, kind, key, path)
	}
	return nil
}

// packDownloadPage returns the release page that serves the local pack, or ""
// when the profile names none.
func packDownloadPage(values map[string]string) string {
	if page, file := values["CF_PAGE_URL"], values["CF_FILE_ID"]; page != "" && file != "" {
		return strings.TrimSuffix(page, "/") + "/files/" + file
	}
	return values["MODPACK_URL"]
}

func (w Workspace) readServer(name string) (string, map[string]string, error) {
	if !catalog.NameValid(name) {
		return "", nil, fmt.Errorf("invalid server name %q", name)
	}
	dir := filepath.Join(w.dir, "servers", name)
	raw, err := os.ReadFile(filepath.Join(dir, profileFile))
	if err != nil {
		return "", nil, fmt.Errorf("read instance %s (create it first): %w", name, err)
	}
	values, err := w.serverValues(raw)
	if err != nil {
		return "", nil, fmt.Errorf("read instance %s: %w", name, err)
	}
	return dir, values, nil
}

func (w Workspace) serverEnv(name string) (map[string]string, error) {
	dir, values, err := w.readServer(name)
	if err != nil {
		return nil, err
	}
	merged, err := w.mergedEnv(values)
	if err != nil {
		return nil, err
	}
	limit := merged["DOCKER_MEM_LIMIT"]
	if limit == "" {
		limit, err = memoryLimit(merged["MEMORY"])
		if err != nil {
			return nil, err
		}
	}
	fallback := ""
	raw, err := os.ReadFile(filepath.Join(w.dir, workspaceDir, defaultServer))
	switch {
	case err == nil:
		fallback = strconv.FormatBool(strings.TrimSpace(string(raw)) == name)
	case !errors.Is(err, os.ErrNotExist):
		return nil, fmt.Errorf("read default server: %w", err)
	}
	return map[string]string{
		"MC_NETWORK_NAME":    w.settings.Project,
		"MC_ROUTER_DOMAIN":   w.settings.RouteDomain,
		"MC_ROUTER_DEFAULT":  fallback,
		"MC_ENV_FILE":        w.DefaultsEnvPath(),
		"SERVER_NAME":        name,
		"SERVER_CONFIG_FILE": filepath.Join(dir, profileFile),
		"CONTAINER_NAME":     w.project(name),
		"SERVER_DATA_DIR":    filepath.Join(dir, "data"),
		"SERVER_MODS_DIR":    filepath.Join(dir, "mods"),
		"SERVER_BACKUP_DIR":  filepath.Join(dir, "backups"),
		"JAVA_VERSION":       merged["JAVA_VERSION"],
		"DOCKER_MEM_LIMIT":   limit,
	}, nil
}

func (w Workspace) serverPrefix() string { return w.settings.Project + "-server-" }

func (w Workspace) project(name string) string { return w.serverPrefix() + name }

func (w Workspace) routerProject() string { return w.settings.Project + "-router" }

func (w Workspace) compose(
	ctx context.Context,
	template string,
	project string,
	env map[string]string,
	out io.Writer,
	args ...string,
) error {
	_, bin, err := ResolveRuntime()
	if err != nil {
		return err
	}
	base := []string{
		"compose", "--project-directory", w.dir, "--project-name", project,
		"--env-file", w.DefaultsEnvPath(), "-f", "-",
	}
	cmd := exec.CommandContext(ctx, bin, append(base, args...)...)
	cmd.Dir = w.dir
	cmd.Env = composeEnv(cmd.Environ(), env)
	cmd.Stdin = strings.NewReader(template)
	tail := &tailWriter{max: composeTailBytes}
	sink := io.MultiWriter(out, tail)
	cmd.Stdout, cmd.Stderr = sink, sink
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		detail := ""
		if lines := tail.lastLines(composeTailLines); lines != "" {
			detail = "\n" + lines
		}
		return fmt.Errorf("%s compose %s: %w%s\nhint: run mcservers doctor to check the container runtime",
			filepath.Base(bin), args[0], err, detail)
	}
	return nil
}

// composeEnv adds the template variables to the environment of a compose call.
func composeEnv(base []string, env map[string]string) []string {
	// podman compose prints a banner about its external compose provider on
	// every call, which hides the real error in the output tail.
	out := append(base, "PODMAN_COMPOSE_WARNING_LOGS=false")
	for key, value := range env {
		out = append(out, key+"="+value)
	}
	return out
}

// The compose output tail keeps the cause of a failure without unbounded memory,
// because compose() also runs `logs --follow`.
const (
	composeTailBytes = 4096
	composeTailLines = 10
)

// tailWriter keeps the last max bytes written to it.
type tailWriter struct {
	max int
	buf []byte
}

func (t *tailWriter) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if extra := len(t.buf) - t.max; extra > 0 {
		t.buf = t.buf[extra:]
	}
	return len(p), nil
}

func (t *tailWriter) lastLines(n int) string {
	lines := strings.Split(strings.TrimSpace(string(t.buf)), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func dockerOutput(ctx context.Context, args ...string) (string, error) {
	_, bin, err := ResolveRuntime()
	if err != nil {
		return "", err
	}
	return runtimeOutput(ctx, bin, args...)
}

func runtimeOutput(ctx context.Context, bin string, args ...string) (string, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	out := strings.TrimSpace(string(raw))
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = out
		}
		if detail != "" {
			return "", fmt.Errorf("%s %s: %w: %s", filepath.Base(bin), args[0], err, detail)
		}
		return "", fmt.Errorf("%s %s: %w", filepath.Base(bin), args[0], err)
	}
	return out, nil
}

func bindPrefix(ip string) string { return net.JoinHostPort(ip, "") }

func memoryLimit(value string) (string, error) {
	if len(value) < 2 {
		return "", errors.New("MEMORY must be a positive number with M or G suffix")
	}
	suffix := strings.ToUpper(value[len(value)-1:])
	heap, err := strconv.ParseUint(value[:len(value)-1], 10, 32)
	if err != nil || heap == 0 || suffix != "M" && suffix != "G" {
		return "", errors.New("MEMORY must be a positive number with M or G suffix")
	}
	if suffix == "G" {
		heap *= 1024
	}
	return fmt.Sprintf("%dM", heap+heap*35/100+256), nil
}
