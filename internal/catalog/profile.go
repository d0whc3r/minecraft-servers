package catalog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// SupportedTypes lists the server types accepted by profile generation.
var SupportedTypes = []string{
	"VANILLA",
	"PAPER",
	"FABRIC",
	"FORGE",
	"NEOFORGE",
	"AUTO_CURSEFORGE",
	"MODRINTH",
}

// ProfileSpec describes a custom server profile to render into a .env file.
type ProfileSpec struct {
	Name        string
	Type        string
	Version     string
	Memory      string
	JavaVersion string
	Modpack     string
	MaxPlayers  int
	Difficulty  string
	MOTD        string
	Extra       []string
}

// ValidateMemory checks that value is a positive integer with an M or G suffix.
func ValidateMemory(value string) error {
	if len(value) < 2 {
		return errors.New("MEMORY must be a positive number with M or G suffix (for example 4G or 2048M)")
	}
	suffix := strings.ToUpper(value[len(value)-1:])
	heap, err := strconv.ParseUint(value[:len(value)-1], 10, 32)
	if err != nil || heap == 0 || (suffix != "M" && suffix != "G") {
		return errors.New("MEMORY must be a positive number with M or G suffix (for example 4G or 2048M)")
	}
	return nil
}

// ValidateEnv parses and validates the contents of a profile .env file.
func ValidateEnv(raw []byte) (map[string]string, error) {
	env, err := ParseEnv(raw)
	if err != nil {
		return nil, err
	}
	for _, key := range []string{"TYPE", "VERSION", "MEMORY"} {
		if env[key] == "" {
			return nil, fmt.Errorf("required setting %s is missing", key)
		}
	}
	if err := ValidateMemory(env["MEMORY"]); err != nil {
		return nil, err
	}
	if portStr := env["RCON_PORT"]; portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return nil, errors.New("RCON_PORT must be between 1 and 65535")
		}
	}
	return env, nil
}

// ValidateProfile checks both the profile identifier and its .env contents.
func ValidateProfile(id string, raw []byte) error {
	if !NameValid(id) {
		return fmt.Errorf("invalid profile name %q (use lowercase letters, digits, and hyphens)", id)
	}
	_, err := ValidateEnv(raw)
	return err
}

// RenderProfile builds a validated .env profile from spec.
func RenderProfile(spec ProfileSpec) ([]byte, error) {
	name := strings.TrimSpace(spec.Name)
	if name != "" && !NameValid(name) {
		return nil, fmt.Errorf("invalid profile name %q (use lowercase letters, digits, and hyphens)", name)
	}
	serverType := strings.ToUpper(strings.TrimSpace(spec.Type))
	if serverType == "" {
		return nil, errors.New("TYPE is required")
	}
	version := strings.TrimSpace(spec.Version)
	if version == "" {
		return nil, errors.New("VERSION is required")
	}
	memory := strings.ToUpper(strings.TrimSpace(spec.Memory))
	if err := ValidateMemory(memory); err != nil {
		return nil, err
	}

	modpack := strings.TrimSpace(spec.Modpack)
	if (serverType == "AUTO_CURSEFORGE" || serverType == "MODRINTH") && modpack == "" {
		return nil, fmt.Errorf("modpack URL or slug is required for TYPE=%s", serverType)
	}

	difficulty := strings.ToLower(strings.TrimSpace(spec.Difficulty))
	if difficulty != "" && !slices.Contains([]string{"peaceful", "easy", "normal", "hard"}, difficulty) {
		return nil, fmt.Errorf("invalid difficulty %q (use peaceful, easy, normal, or hard)", difficulty)
	}
	if spec.MaxPlayers < 0 || spec.MaxPlayers > 1000 {
		return nil, errors.New("max players must be between 1 and 1000")
	}

	var b strings.Builder
	if name != "" {
		fmt.Fprintf(&b, "# %s - Custom Minecraft server profile\n", name)
		fmt.Fprintf(&b, "SERVER_NAME=%s\n", name)
	} else {
		b.WriteString("# Custom Minecraft server profile\n")
	}
	fmt.Fprintf(&b, "TYPE=%s\n", serverType)
	fmt.Fprintf(&b, "VERSION=%s\n", version)
	fmt.Fprintf(&b, "MEMORY=%s\n", memory)
	if java := strings.TrimSpace(spec.JavaVersion); java != "" {
		fmt.Fprintf(&b, "JAVA_VERSION=%s\n", java)
	}
	if modpack != "" {
		switch serverType {
		case "MODRINTH":
			fmt.Fprintf(&b, "MODRINTH_MODPACK=%s\n", modpack)
		case "AUTO_CURSEFORGE":
			if strings.HasPrefix(modpack, "http://") || strings.HasPrefix(modpack, "https://") {
				fmt.Fprintf(&b, "CF_PAGE_URL=%s\n", modpack)
			} else {
				fmt.Fprintf(&b, "CF_SLUG=%s\n", modpack)
			}
		default:
			fmt.Fprintf(&b, "MODPACK=%s\n", modpack)
		}
	}
	b.WriteString("ENABLE_RCON=true\n")
	if spec.MaxPlayers > 0 {
		fmt.Fprintf(&b, "MAX_PLAYERS=%d\n", spec.MaxPlayers)
	}
	if difficulty != "" {
		fmt.Fprintf(&b, "DIFFICULTY=%s\n", difficulty)
	}
	if motd := strings.TrimSpace(spec.MOTD); motd != "" {
		fmt.Fprintf(&b, "MOTD=%s\n", formatEnvValue(motd))
	}
	for _, rawLine := range spec.Extra {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}

	rendered := []byte(b.String())
	if _, err := ValidateEnv(rendered); err != nil {
		return nil, err
	}
	return rendered, nil
}

// ApplyOverrides updates or appends KEY=VALUE overrides onto an existing .env profile.
func ApplyOverrides(base []byte, overrides map[string]string, extra []string) ([]byte, error) {
	if _, err := ParseEnv(base); err != nil {
		return nil, err
	}

	merged := make(map[string]string, len(overrides)+len(extra))
	var order []string
	for k, v := range overrides {
		if v == "" {
			continue
		}
		merged[k] = v
		order = append(order, k)
	}
	slices.Sort(order)

	for _, rawLine := range extra {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		parsed, err := ParseEnv([]byte(line + "\n"))
		if err != nil {
			return nil, fmt.Errorf("invalid extra setting %q: %w", line, err)
		}
		for k, v := range parsed {
			if _, exists := merged[k]; !exists {
				order = append(order, k)
			}
			merged[k] = v
		}
	}

	seen := make(map[string]bool, len(merged))
	var out strings.Builder
	lines := strings.Split(strings.TrimRight(string(base), "\r\n"), "\n")
	for _, line := range lines {
		trimmed := strings.Trim(line, " \t\r")
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			if key, _, ok := strings.Cut(trimmed, "="); ok {
				key = strings.TrimSpace(key)
				if val, replace := merged[key]; replace {
					fmt.Fprintf(&out, "%s=%s\n", key, formatEnvValue(val))
					seen[key] = true
					continue
				}
			}
		}
		out.WriteString(strings.TrimRight(line, "\r"))
		out.WriteByte('\n')
	}
	for _, key := range order {
		if seen[key] {
			continue
		}
		fmt.Fprintf(&out, "%s=%s\n", key, formatEnvValue(merged[key]))
	}

	result := []byte(out.String())
	if _, err := ValidateEnv(result); err != nil {
		return nil, err
	}
	return result, nil
}

// WriteLocalProfile validates and writes a local profile into <workspace>/profiles/<name>.env.
func WriteLocalProfile(workspaceDir, name string, raw []byte, force bool) (string, error) {
	if err := ValidateProfile(name, raw); err != nil {
		return "", err
	}
	profilesDir := filepath.Join(workspaceDir, "profiles")
	if err := os.MkdirAll(profilesDir, 0o700); err != nil {
		return "", fmt.Errorf("create profiles directory: %w", err)
	}
	target := filepath.Join(profilesDir, name+".env")
	if !force {
		if _, err := os.Lstat(target); err == nil {
			return "", fmt.Errorf("local profile %q already exists at %s (pass --force to overwrite)", name, target)
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	if err := os.WriteFile(target, raw, 0o600); err != nil {
		return "", fmt.Errorf("write local profile %s: %w", target, err)
	}
	return target, nil
}

func formatEnvValue(value string) string {
	if value == "" {
		return ""
	}
	if strings.ContainsAny(value, " \t#\"'") {
		escaped := strings.ReplaceAll(value, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		return `"` + escaped + `"`
	}
	return value
}
