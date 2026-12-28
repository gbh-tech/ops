// Package local holds the "ops local" commands, which run the apps of the
// repository on a developer machine with Docker Compose.
package local

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"

	"ops/pkg/config"
	pkglocal "ops/pkg/local"
	"ops/pkg/secretstore"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

// composeDir is the directory of the generated Compose files, relative to
// the repository root. It has a .gitignore that excludes all its files.
var composeDir = filepath.Join(".ops", "local")

// composeFilePath returns the generated Compose file of a mode, relative to
// the repository root. Each mode has its own file: a command in the dev mode
// and a command in the normal mode can run at the same time, and neither
// reads the file of the other.
func composeFilePath(dev bool) string {
	if dev {
		return filepath.Join(composeDir, "compose.dev.yaml")
	}
	return filepath.Join(composeDir, "compose.yaml")
}

var Command = &cobra.Command{
	Use:   "local",
	Short: "Run the apps of the repository on this machine with Docker Compose",
	Long: `Run the local environment of the repository with Docker Compose.

A unit is part of the local environment when its deploy/config.toml has the
[local] section (or the section that local.env names). The dependencies, such
as a database, come from local.dependencies in the ops config.

A repository that has its own Compose file sets local.compose_file, and the
commands run that file as it is.

ops reads the secrets of each unit from the secret provider and passes them to
Docker Compose in memory. ops writes no secret value to a file.

"ops local env" gives the same values to a process that runs on this machine
without Docker.`,
}

var deployCmd = &cobra.Command{
	Use:   "deploy [unit...]",
	Short: "Build and start the local environment, or update it after a change",
	Long: `Build the image of each unit, then create or update the containers.

Without arguments the command starts all the units. With unit names it starts
those units and the dependencies.

--dev selects the dev mode: a unit with a [local.dev] table gets the bind
mounts and the command of that table, for example to reload on a file change.`,
	Example: `  ops local deploy
  ops local deploy --dev
  ops local deploy public-api`,
	Run: func(cmd *cobra.Command, args []string) {
		dev, _ := cmd.Flags().GetBool("dev")
		if runRepoCompose(dev, append([]string{"up", "--detach", "--build", "--remove-orphans"}, args...)) {
			return
		}
		s := prepare(dev)
		s.requireServices(args)
		runCompose(append(s.fileArgs("up", "--detach", "--build", "--remove-orphans"), args...), s.secretEnv(args))
	},
}

var sleepCmd = &cobra.Command{
	Use:     "sleep",
	Aliases: []string{"stop", "pause"},
	Short:   "Stop the containers of the local environment and keep its data",
	Args:    cobra.NoArgs,
	Run: func(_ *cobra.Command, _ []string) {
		runCompose(projectArgs(loadProject(), "stop"), nil)
	},
}

var wakeCmd = &cobra.Command{
	Use:     "wake",
	Aliases: []string{"start", "unpause"},
	Short:   "Start the stopped containers of the local environment",
	Args:    cobra.NoArgs,
	Run: func(_ *cobra.Command, _ []string) {
		runCompose(projectArgs(loadProject(), "start"), nil)
	},
}

var destroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "Remove the containers and the network of the local environment",
	Long: `Remove the containers and the network of the local environment.

The named volumes stay, so the data of a database is there after the next
deploy. --volumes also removes the named volumes, and the data with them.`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, _ []string) {
		volumes, _ := cmd.Flags().GetBool("volumes")
		args := projectArgs(loadProject(), "down", "--remove-orphans")
		if volumes {
			args = append(args, "--volumes")
		}
		runCompose(args, nil)
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the containers of the local environment",
	Args:  cobra.NoArgs,
	Run: func(_ *cobra.Command, _ []string) {
		runCompose(projectArgs(loadProject(), "ps", "--all"), nil)
	},
}

var logsCmd = &cobra.Command{
	Use:   "logs [unit...]",
	Short: "Print the logs of the local environment, or of the named units",
	Run: func(cmd *cobra.Command, args []string) {
		follow, _ := cmd.Flags().GetBool("follow")
		tail, _ := cmd.Flags().GetInt("tail")
		composeArgs := projectArgs(loadProject(), "logs", "--tail", strconv.Itoa(tail))
		if follow {
			composeArgs = append(composeArgs, "--follow")
		}
		runCompose(append(composeArgs, args...), nil)
	},
}

var runCmd = &cobra.Command{
	Use:   "run <unit> [-- command...]",
	Short: "Run a one-off command in a new container of a unit",
	Long: `Run a one-off command in a new container of a unit, with the environment
and the secrets of that unit. The container is removed when the command ends.
Without a command the container runs the command of the unit.`,
	Example: `  ops local run public-api -- npm run migrate
  ops local run --dev public-api -- sh`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dev, _ := cmd.Flags().GetBool("dev")
		if runRepoCompose(dev, append([]string{"run", "--rm"}, args...)) {
			return
		}
		s := prepare(dev)
		s.requireServices(args[:1])
		runCompose(append(s.fileArgs("run", "--rm"), args...), s.secretEnv(args[:1]))
	},
}

// runRepoCompose returns false when the config sets no local.compose_file.
func runRepoCompose(dev bool, verb []string) bool {
	cfg := config.LoadConfig()
	if cfg.Local.ComposeFile == "" {
		return false
	}
	if dev {
		log.Fatal("--dev needs the units of ops; local.compose_file has its own mounts and commands")
	}
	runCompose(repoComposeArgs(projectName(cfg), cfg.Local.ComposeFile, verb...), nil)
	return true
}

// repoComposeArgs sets no --project-directory, so the relative paths in the
// file resolve from its own directory.
func repoComposeArgs(project, file string, verb ...string) []string {
	return append([]string{"compose", "--project-name", project, "--file", file}, verb...)
}

// session is the rendered local environment of one command.
type session struct {
	cfg      *config.OpsConfig
	env      string
	project  string
	root     string
	units    []pkglocal.DiscoveredUnit
	rendered *pkglocal.Rendered
	// file is the absolute path of the Compose file of this command.
	file string
}

// loadProject returns the Compose project name of the repository. The
// commands that only read or stop the environment need nothing else: Docker
// Compose finds the containers by the project name.
func loadProject() string {
	return projectName(config.LoadConfig())
}

func projectName(cfg *config.OpsConfig) string {
	name := cfg.Local.Project
	if name == "" {
		name = cfg.Project
	}
	project := pkglocal.ProjectName(name)
	if project == "" {
		log.Fatal("The Compose project name is empty; set local.project or project in the ops config")
	}
	return project
}

// prepare renders the local environment and writes the Compose file.
func prepare(dev bool) *session {
	cfg := config.LoadConfig()
	root, err := os.Getwd()
	if err != nil {
		log.Fatal("Failed to read the working directory", "err", err)
	}

	env := cfg.Local.ResolvedEnv()
	units, err := pkglocal.Discover(cfg, env)
	if err != nil {
		log.Fatal("Failed to read the units", "err", err)
	}
	if len(units) == 0 {
		log.Fatal(fmt.Sprintf("No unit declares the [%s] section in its deploy config", env))
	}

	plain := make([]pkglocal.Unit, 0, len(units))
	for _, u := range units {
		plain = append(plain, u.Unit)
	}
	rendered, err := pkglocal.Render(plain, cfg.Local.Dependencies, pkglocal.Options{
		Project:  projectName(cfg),
		RepoRoot: root,
		Dev:      dev,
	})
	if err != nil {
		log.Fatal("Failed to render the local environment", "err", err)
	}
	file := filepath.Join(root, composeFilePath(dev))
	if err := writeComposeFile(file, rendered); err != nil {
		log.Fatal("Failed to write the Compose file", "err", err)
	}

	return &session{
		cfg: cfg, env: env, project: rendered.Compose.Name, root: root,
		units: units, rendered: rendered, file: file,
	}
}

// writeComposeFile writes the Compose file at path and a .gitignore that
// keeps the directory out of version control. It writes a temporary file and
// renames it, so a command that runs at the same time reads a complete file.
func writeComposeFile(path string, rendered *pkglocal.Rendered) error {
	data, err := rendered.YAML()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n"), 0o644); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// requireServices fatals when a name is not a service of the environment.
func (s *session) requireServices(names []string) {
	for _, name := range names {
		if _, ok := s.rendered.Compose.Services[name]; !ok {
			known := make([]string, 0, len(s.rendered.Compose.Services))
			for service := range s.rendered.Compose.Services {
				known = append(known, service)
			}
			slices.Sort(known)
			log.Fatal("Unknown unit", "unit", name, "known", known)
		}
	}
}

// fileArgs returns the docker arguments of a command that needs the Compose
// file.
func (s *session) fileArgs(verb ...string) []string {
	return fileArgs(s.project, s.root, s.file, verb...)
}

// secretEnv fetches the secrets of the selected units and returns them as
// "NAME=value" entries for the environment of Docker Compose. An empty
// selection means all the units.
func (s *session) secretEnv(selected []string) []string {
	// The store makes this check, but the returns below come before the
	// store. Without it, a config that the store rejects stops the command
	// only when a unit declares a secret.
	if _, err := s.cfg.Secrets.ResolvedPersonalName(); err != nil {
		log.Fatal("Invalid secrets config", "err", err)
	}
	if len(s.rendered.SecretVars) == 0 {
		return nil
	}
	values := map[string]map[string]string{}
	units := unitsWithSecrets(s.units, selected)
	if len(units) == 0 {
		return secretEnviron(s.rendered.SecretVars, values)
	}

	cfg, err := secretConfig(s.cfg, s.env)
	if err != nil {
		log.Fatal("No AWS account for the local environment. Add it to aws.accounts in the ops config.", "env", s.env, "err", err)
	}
	store, err := secretstore.ForConfig(cfg)
	if err != nil {
		log.Fatal("Invalid secrets config", "err", err)
	}

	ctx := context.Background()
	for _, unit := range units {
		specs, err := store.Resolve(unit.AppConfig, s.env, unit.SecretsName)
		if err != nil {
			log.Fatal("Cannot resolve the secrets", "unit", unit.ID, "err", err)
		}
		log.Info("Reading the secrets", "unit", unit.ID, "provider", store.Provider, "count", len(specs))
		unitValues, err := store.Values(ctx, specs)
		if err != nil {
			log.Fatal("Failed to fetch the secrets", "unit", unit.ID, "provider", store.Provider, "err", err)
		}
		values[unit.ID] = unitValues
	}

	// The Compose file has a variable only for a secret that a unit declares,
	// so the personal secret replaces the values of those names only.
	personal := personalValues(ctx, store)
	for _, unit := range units {
		if names := overlayDeclared(values[unit.ID], personal); len(names) > 0 {
			log.Info("The personal secret replaces values", "unit", unit.ID, "names", names)
		}
	}
	return secretEnviron(s.rendered.SecretVars, values)
}

// personalValues reads the personal secret of the developer and returns its
// values, or nil when the config sets none or the developer has none.
func personalValues(ctx context.Context, store *secretstore.Store) map[string]string {
	if !store.HasPersonal() {
		return nil
	}
	personal, err := store.Personal(ctx)
	if err != nil {
		log.Fatal("Failed to read the personal secret", "err", err)
	}
	switch {
	case personal.Skipped != "":
		log.Warn("No personal secret: " + personal.Skipped)
	case personal.Values != nil:
		log.Info("Read the personal secret", "name", personal.Name, "count", len(personal.Values))
	}
	return personal.Values
}

// overlayDeclared replaces each value of values that personal also has, and
// returns the names that it replaced, sorted. It adds no name to values.
func overlayDeclared(values, personal map[string]string) []string {
	names := []string{}
	for name := range values {
		if value, ok := personal[name]; ok {
			values[name] = value
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func unitsWithSecrets(units []pkglocal.DiscoveredUnit, selected []string) []pkglocal.DiscoveredUnit {
	out := []pkglocal.DiscoveredUnit{}
	for _, unit := range units {
		if len(unit.Secrets) > 0 && isSelected(selected, unit.ID) {
			out = append(out, unit)
		}
	}
	return out
}

func secretConfig(cfg *config.OpsConfig, env string) (*config.OpsConfig, error) {
	provider, err := cfg.Secrets.ResolvedProvider()
	if err != nil {
		return nil, err
	}
	if provider != config.SecretsProviderAWS {
		return cfg, nil
	}
	return cfg.ForEnv(env)
}

func isSelected(selected []string, unit string) bool {
	return len(selected) == 0 || slices.Contains(selected, unit)
}

// secretEnviron returns one "VAR=value" entry for each secret variable of the
// Compose file. A unit without fetched values gets empty variables, so Docker
// Compose does not warn about a variable that is not set.
func secretEnviron(vars []pkglocal.SecretVar, values map[string]map[string]string) []string {
	out := make([]string, 0, len(vars))
	for _, v := range vars {
		out = append(out, v.Var+"="+values[v.Unit][v.Name])
	}
	return out
}

// fileArgs returns the docker arguments of a command that reads the Compose
// file.
func fileArgs(project, root, file string, verb ...string) []string {
	args := []string{"compose", "--project-name", project, "--project-directory", root, "--file", file}
	return append(args, verb...)
}

// projectArgs returns the docker arguments of a command that finds the
// containers by the project name and does not read the Compose file. With
// --project-name and without --file, Docker Compose loads no Compose file,
// so a compose.yaml of the repository has no effect on these commands.
func projectArgs(project string, verb ...string) []string {
	return append([]string{"compose", "--project-name", project}, verb...)
}

// runCompose runs docker with the terminal of the caller and stops the
// process with the exit code of docker when it fails.
func runCompose(args []string, extraEnv []string) {
	path, err := exec.LookPath("docker")
	if err != nil {
		log.Fatal("docker is not installed or not in PATH; ops local needs Docker with the Compose plugin")
	}
	cmd := exec.Command(path, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), extraEnv...)

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		log.Fatal("Failed to run docker compose", "err", err)
	}
}

func init() {
	deployCmd.Flags().Bool("dev", false, "Use the bind mounts and the command of the [local.dev] table of each unit")
	runCmd.Flags().Bool("dev", false, "Use the bind mounts of the [local.dev] table of the unit")
	destroyCmd.Flags().Bool("volumes", false, "Also remove the named volumes and their data")
	logsCmd.Flags().BoolP("follow", "f", false, "Follow the log output")
	logsCmd.Flags().Int("tail", 100, "Number of lines to show from the end of the logs of each container")

	Command.AddCommand(deployCmd, sleepCmd, wakeCmd, destroyCmd, statusCmd, logsCmd, runCmd, envCmd)
}
