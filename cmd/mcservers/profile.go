package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

const profileUsage = `Usage: mcservers profile <subcommand> [flags]

  init [NAME] [flags]        Create a custom local .env profile (interactive or with flags)
  validate <PATH|PROFILE>    Validate a .env profile file or catalog profile
  show <PROFILE>             Print the .env contents of an official or local profile

Examples:
  mcservers profile init my-paper --type PAPER --version 1.21.4 --memory 4G
  mcservers profile init my-atm --from official:all-the-mods-10 --memory 12G
  mcservers profile init
  mcservers profile validate profiles/my-paper.env
  mcservers profile show official:vanilla`

type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, ", ") }

func (s *stringSliceFlag) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func runProfile(dir string, args []string, in io.Reader, out, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintln(out, profileUsage)
		return nil
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "init":
		return runProfileInit(dir, rest, in, out, stderr)
	case "validate":
		return runProfileValidate(dir, rest, out)
	case "show":
		return runProfileShow(dir, rest, out)
	default:
		return fmt.Errorf("unknown profile subcommand %q\n\n%s", sub, profileUsage)
	}
}

func runProfileInit(dir string, args []string, in io.Reader, out, stderr io.Writer) error {
	// Support both `mcservers profile init NAME --flags` and `mcservers profile init --flags NAME`.
	var positionalName string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		positionalName = args[0]
		args = args[1:]
	}

	flags := flag.NewFlagSet("profile init", flag.ContinueOnError)
	flags.SetOutput(stderr)
	from := flags.String("from", "", "clone an existing official:ID or local:ID profile as the starting point")
	serverType := flags.String("type", "", "server type: VANILLA, PAPER, FABRIC, FORGE, NEOFORGE, AUTO_CURSEFORGE, MODRINTH")
	mcVersion := flags.String("version", "", "Minecraft version (e.g. 1.21.4 or LATEST)")
	memory := flags.String("memory", "", "JVM heap memory (e.g. 4G, 8G, 2048M)")
	javaVer := flags.String("java", "", "Java image tag (e.g. java21, java17, java25)")
	modpack := flags.String("modpack", "", "CurseForge URL/slug or Modrinth slug (for AUTO_CURSEFORGE / MODRINTH)")
	maxPlayers := flags.Int("max-players", 0, "maximum player count (1-1000)")
	difficulty := flags.String("difficulty", "", "difficulty: peaceful, easy, normal, hard")
	motd := flags.String("motd", "", "server MOTD")
	force := flags.Bool("force", false, "overwrite an existing local profile")
	output := flags.String("output", "", "write to a custom file path (or '-' for stdout) instead of profiles/<name>.env")
	interactive := flags.Bool("interactive", false, "prompt interactively for profile settings")
	var extras stringSliceFlag
	flags.Var(&extras, "extra", "extra KEY=VALUE setting (repeatable)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		if positionalName != "" || flags.NArg() > 1 {
			return errors.New("usage: mcservers profile init [NAME] [flags]")
		}
		positionalName = flags.Arg(0)
	}

	name := strings.TrimSpace(positionalName)
	useInteractive := *interactive || (name == "" && *from == "" && *serverType == "")

	var rendered []byte
	var err error

	if useInteractive {
		spec := catalog.ProfileSpec{
			Name:        name,
			Type:        *serverType,
			Version:     *mcVersion,
			Memory:      *memory,
			JavaVersion: *javaVer,
			Modpack:     *modpack,
			MaxPlayers:  *maxPlayers,
			Difficulty:  *difficulty,
			MOTD:        *motd,
			Extra:       extras,
		}
		spec, err = promptProfileSpec(in, out, spec)
		if err != nil {
			return err
		}
		name = spec.Name
		rendered, err = catalog.RenderProfile(spec)
		if err != nil {
			return err
		}
	} else if *from != "" {
		if name == "" {
			return errors.New("profile name is required when using --from (usage: mcservers profile init NAME --from official:ID)")
		}
		if !catalog.NameValid(name) {
			return fmt.Errorf("invalid profile name %q (use lowercase letters, digits, and hyphens)", name)
		}
		profiles, openErr := catalog.Open(dir, version)
		if openErr != nil {
			return openErr
		}
		base, resolveErr := profiles.Resolve(*from)
		if resolveErr != nil {
			return resolveErr
		}
		overrides := map[string]string{
			"SERVER_NAME": name,
		}
		if *serverType != "" {
			overrides["TYPE"] = strings.ToUpper(strings.TrimSpace(*serverType))
		}
		if *mcVersion != "" {
			overrides["VERSION"] = strings.TrimSpace(*mcVersion)
		}
		if *memory != "" {
			overrides["MEMORY"] = strings.ToUpper(strings.TrimSpace(*memory))
		}
		if *javaVer != "" {
			overrides["JAVA_VERSION"] = strings.TrimSpace(*javaVer)
		}
		if *maxPlayers > 0 {
			overrides["MAX_PLAYERS"] = strconv.Itoa(*maxPlayers)
		}
		if *difficulty != "" {
			overrides["DIFFICULTY"] = strings.ToLower(strings.TrimSpace(*difficulty))
		}
		if *motd != "" {
			overrides["MOTD"] = strings.TrimSpace(*motd)
		}
		if *modpack != "" {
			mp := strings.TrimSpace(*modpack)
			if strings.EqualFold(*serverType, "MODRINTH") || strings.Contains(string(base.Env), "MODRINTH_MODPACK=") {
				overrides["MODRINTH_MODPACK"] = mp
			} else if strings.HasPrefix(mp, "http://") || strings.HasPrefix(mp, "https://") {
				overrides["CF_PAGE_URL"] = mp
			} else {
				overrides["CF_SLUG"] = mp
			}
		}
		rendered, err = catalog.ApplyOverrides(base.Env, overrides, extras)
		if err != nil {
			return err
		}
	} else {
		if name == "" {
			return errors.New("profile name is required (usage: mcservers profile init NAME --type PAPER --version 1.21.4 --memory 4G)")
		}
		ver := strings.TrimSpace(*mcVersion)
		if ver == "" {
			ver = "LATEST"
		}
		mem := strings.TrimSpace(*memory)
		if mem == "" {
			mem = "4G"
		}
		t := strings.TrimSpace(*serverType)
		if t == "" {
			t = "PAPER"
		}
		rendered, err = catalog.RenderProfile(catalog.ProfileSpec{
			Name:        name,
			Type:        t,
			Version:     ver,
			Memory:      mem,
			JavaVersion: *javaVer,
			Modpack:     *modpack,
			MaxPlayers:  *maxPlayers,
			Difficulty:  *difficulty,
			MOTD:        *motd,
			Extra:       extras,
		})
		if err != nil {
			return err
		}
	}

	if *output == "-" {
		_, err = out.Write(rendered)
		return err
	}
	if *output != "" {
		if !*force {
			if _, statErr := os.Lstat(*output); statErr == nil {
				return fmt.Errorf("file %s already exists (pass --force to overwrite)", *output)
			}
		}
		if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(*output, rendered, 0o600); err != nil {
			return err
		}
		fmt.Fprintf(out, "Profile saved to %s\n", *output)
		return nil
	}

	savedPath, err := catalog.WriteLocalProfile(dir, name, rendered, *force)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Profile saved to %s\n", savedPath)
	fmt.Fprintf(out, "Next steps:\n  mcservers create %s local:%s\n  mcservers start %s\n", name, name, name)
	return nil
}

func promptProfileSpec(in io.Reader, out io.Writer, spec catalog.ProfileSpec) (catalog.ProfileSpec, error) {
	reader := bufio.NewReader(in)
	ask := func(label, fallback string) (string, error) {
		if fallback != "" {
			fmt.Fprintf(out, "%s [%s]: ", label, fallback)
		} else {
			fmt.Fprintf(out, "%s: ", label)
		}
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		val := strings.TrimSpace(line)
		if val == "" {
			return fallback, nil
		}
		return val, nil
	}

	var err error
	if spec.Name == "" {
		spec.Name, err = ask("Profile name (lowercase letters, digits, hyphens)", "my-server")
		if err != nil {
			return spec, err
		}
	}
	if spec.Type == "" {
		spec.Type, err = ask("Server type (VANILLA, PAPER, FABRIC, FORGE, NEOFORGE, AUTO_CURSEFORGE, MODRINTH)", "PAPER")
		if err != nil {
			return spec, err
		}
	}
	spec.Type = strings.ToUpper(strings.TrimSpace(spec.Type))

	if (spec.Type == "AUTO_CURSEFORGE" || spec.Type == "MODRINTH") && spec.Modpack == "" {
		spec.Modpack, err = ask("Modpack URL or slug", "")
		if err != nil {
			return spec, err
		}
	}
	if spec.Version == "" {
		spec.Version, err = ask("Minecraft version", "LATEST")
		if err != nil {
			return spec, err
		}
	}
	if spec.Memory == "" {
		spec.Memory, err = ask("Memory (e.g. 4G, 8G)", "4G")
		if err != nil {
			return spec, err
		}
	}
	if spec.JavaVersion == "" {
		spec.JavaVersion, err = ask("Java image tag (optional, e.g. java21, java17)", "")
		if err != nil {
			return spec, err
		}
	}
	if spec.Difficulty == "" {
		spec.Difficulty, err = ask("Difficulty (peaceful, easy, normal, hard)", "normal")
		if err != nil {
			return spec, err
		}
	}
	if spec.MaxPlayers == 0 {
		rawPlayers, err := ask("Max players", "20")
		if err != nil {
			return spec, err
		}
		if rawPlayers != "" {
			n, convErr := strconv.Atoi(rawPlayers)
			if convErr != nil {
				return spec, fmt.Errorf("invalid max players %q", rawPlayers)
			}
			spec.MaxPlayers = n
		}
	}
	if spec.MOTD == "" {
		spec.MOTD, err = ask("MOTD (optional)", "")
		if err != nil {
			return spec, err
		}
	}
	return spec, nil
}

func runProfileValidate(dir string, args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: mcservers profile validate <PATH|PROFILE>")
	}
	target := args[0]

	var raw []byte
	var env map[string]string
	var err error

	isFile := strings.HasSuffix(target, ".env") || strings.ContainsRune(target, os.PathSeparator) || strings.ContainsRune(target, '/')
	if !isFile {
		if info, statErr := os.Stat(target); statErr == nil && !info.IsDir() {
			isFile = true
		}
	}

	if isFile {
		raw, err = os.ReadFile(target)
		if err != nil {
			return fmt.Errorf("read %s: %w", target, err)
		}
		if strings.HasSuffix(target, ".env") {
			id := strings.TrimSuffix(filepath.Base(target), ".env")
			if !catalog.NameValid(id) {
				return fmt.Errorf("invalid profile filename %q: stem must use lowercase letters, digits, and hyphens", filepath.Base(target))
			}
		}
		env, err = catalog.ValidateEnv(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
	} else {
		profiles, openErr := catalog.Open(dir, version)
		if openErr != nil {
			return openErr
		}
		profile, resolveErr := profiles.Resolve(target)
		if resolveErr != nil {
			return resolveErr
		}
		env, err = catalog.ValidateEnv(profile.Env)
		if err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
	}

	fmt.Fprintf(out, "Profile %s is valid (TYPE=%s, VERSION=%s, MEMORY=%s).\n", target, env["TYPE"], env["VERSION"], env["MEMORY"])
	return nil
}

func runProfileShow(dir string, args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: mcservers profile show <PROFILE>")
	}
	profiles, err := catalog.Open(dir, version)
	if err != nil {
		return err
	}
	profile, err := profiles.Resolve(args[0])
	if err != nil {
		return err
	}
	_, err = out.Write(profile.Env)
	return err
}
