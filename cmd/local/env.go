package local

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	pkgapp "ops/pkg/app"
	"ops/pkg/config"
	pkglocal "ops/pkg/local"
	"ops/pkg/secretstore"
	"ops/pkg/shellenv"
	"ops/pkg/utils"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:   "env [unit] [-- command...]",
	Short: "Print the values of a unit as shell export statements, or run a command with them",
	Long: `Give the values of the local environment to a process that runs on this
machine without Docker.

With a unit, the values are the environment of the [global] and [local]
sections of its deploy config, then the secrets of the [local] section, which
ops reads from the secret provider. Without a unit, the values are the secrets
of all the units, and no environment value: those differ between units. In
single-repo mode the repository has one unit, and its name is optional.

When the ops config sets secrets.personal.name, ops then reads the personal
secret of the developer. Each of its keys becomes a variable, and replaces a
value of the same name.

Without a command, ops prints "export NAME='value'" lines. Load them into the
current shell with eval:

  eval "$(ops local env public-api)"

With a command after "--", ops prints no value and runs the command on this
machine with the values in its environment. The command starts in the
repository root, where ops runs. The exit code is that of the command.

On an error ops prints nothing on stdout, starts no command, and exits with a
non-zero status, so eval never loads a partial set of variables. When stdout
is a terminal ops prints the variable names only, never the values.`,
	Example: `  eval "$(ops local env public-api)"
  ops local env public-api -- npm run dev
  ops local env`,
	Run: func(cmd *cobra.Command, args []string) {
		// LoadConfig sets AWS_PROFILE and AWS_REGION for the commands that ops
		// starts. The command of the caller must not get them, so the
		// environment is read first.
		environ := os.Environ()

		unitName, command, err := splitEnvArgs(args, cmd.ArgsLenAtDash())
		if err != nil {
			log.Fatal(err.Error())
		}

		values := localValues(unitName)
		script, err := shellenv.Exports(values)
		if err != nil {
			log.Fatal("Cannot export the values", "err", err)
		}

		if len(command) > 0 {
			execCommand(command, commandEnviron(environ, values))
		}
		if len(values) == 0 {
			log.Warn("The selection has no environment value and no secret")
			return
		}
		if utils.IsTerminal(os.Stdout) {
			log.Warn("stdout is a terminal: ops prints the variable names only. Load the values with eval \"$(ops local env ...)\"")
			for _, name := range shellenv.Names(values) {
				fmt.Println(name)
			}
			return
		}
		if _, err := os.Stdout.WriteString(script); err != nil {
			log.Fatal("Failed to write the export statements", "err", err)
		}
	},
}

// splitEnvArgs returns the unit and the command of "ops local env". dashAt is
// the result of ArgsLenAtDash: the number of arguments before "--", or -1
// when the command line has no "--".
func splitEnvArgs(args []string, dashAt int) (unit string, command []string, err error) {
	before := args
	if dashAt >= 0 {
		before, command = args[:dashAt], args[dashAt:]
		if len(command) == 0 {
			return "", nil, errors.New("no command after \"--\"; give the command to run, or remove \"--\"")
		}
	}
	switch len(before) {
	case 0:
	case 1:
		unit = before[0]
	default:
		return "", nil, fmt.Errorf(
			"ops local env takes one unit, and got %d arguments; put the command to run after \"--\"",
			len(before),
		)
	}
	return unit, command, nil
}

// selectUnits returns the units that "ops local env" reads. full is true when
// the result is one unit, whose environment values are part of the output. A
// name matches the ID of a unit, or the name of its directory. Without a
// name, a mono-repo gives all the units and full is false.
func selectUnits(units []pkglocal.DiscoveredUnit, name string, monoRepo bool) (selected []pkglocal.DiscoveredUnit, full bool, err error) {
	if name == "" {
		return units, !monoRepo && len(units) == 1, nil
	}
	for _, match := range []func(pkglocal.DiscoveredUnit) bool{
		func(u pkglocal.DiscoveredUnit) bool { return u.ID == name },
		func(u pkglocal.DiscoveredUnit) bool { return filepath.Base(u.Root) == name },
	} {
		for _, unit := range units {
			if match(unit) {
				return []pkglocal.DiscoveredUnit{unit}, true, nil
			}
		}
	}
	known := make([]string, 0, len(units))
	for _, unit := range units {
		known = append(known, unit.ID)
	}
	return nil, false, fmt.Errorf("unknown unit %q; the units of the local environment are: %s", name, strings.Join(known, ", "))
}

// specResolver returns the secrets of the section env of an app config.
// secretstore.Store.Resolve is one.
type specResolver func(appCfg pkgapp.AppConfig, env, serviceName string) ([]pkgapp.EnvSecretSpec, error)

// mergeSecretSpecs returns the secrets of the units as one list, with one
// spec for each variable name, so that one read per secret serves all the
// units. Two units can declare the same variable when both read it from the
// same key of the same secret. It returns an error when they do not: one
// variable cannot hold two values.
func mergeSecretSpecs(units []pkglocal.DiscoveredUnit, env string, resolve specResolver) ([]pkgapp.EnvSecretSpec, error) {
	specs := []pkgapp.EnvSecretSpec{}
	owners := map[string]string{}
	byName := map[string]pkgapp.EnvSecretSpec{}
	for _, unit := range units {
		if len(unit.Secrets) == 0 {
			continue
		}
		unitSpecs, err := resolve(unit.AppConfig, env, unit.SecretsName)
		if err != nil {
			return nil, fmt.Errorf("unit %q: %w", unit.ID, err)
		}
		for _, spec := range unitSpecs {
			first, seen := byName[spec.Name]
			if !seen {
				byName[spec.Name] = spec
				owners[spec.Name] = unit.ID
				specs = append(specs, spec)
				continue
			}
			if first != spec {
				return nil, fmt.Errorf(
					"the units %q and %q read %s from different secrets; name one unit: ops local env <unit>",
					owners[spec.Name], unit.ID, spec.Name,
				)
			}
		}
	}
	return specs, nil
}

// localValues returns the values of the local environment for unitName, or
// for all the units when unitName is empty. It stops the process on an error.
func localValues(unitName string) map[string]string {
	cfg := config.LoadConfig()
	env := cfg.Local.ResolvedEnv()
	units, err := pkglocal.DiscoverValues(cfg, env)
	if err != nil {
		log.Fatal("Failed to read the units", "err", err)
	}
	if len(units) == 0 {
		log.Fatal(fmt.Sprintf("No unit declares the [%s] section in its deploy config", env))
	}
	selected, full, err := selectUnits(units, unitName, cfg.IsMonoRepo())
	if err != nil {
		log.Fatal(err.Error())
	}

	values := map[string]string{}
	if full {
		log.Info("Reading the values", "env", env, "unit", selected[0].ID)
		maps.Copy(values, selected[0].Section.Environment)
	} else {
		log.Info("Reading the secrets of all the units; name a unit to add its environment values", "env", env, "units", len(selected))
	}

	withSecrets := unitsWithSecrets(selected, nil)
	if len(withSecrets) == 0 && cfg.Secrets.Personal.Name == "" {
		return values
	}

	secretCfg, err := secretConfig(cfg, env)
	if err != nil {
		log.Fatal("No AWS account for the local environment. Add it to aws.accounts in the ops config.", "env", env, "err", err)
	}
	store, err := secretstore.ForConfig(secretCfg)
	if err != nil {
		log.Fatal("Invalid secrets config", "err", err)
	}
	specs, err := mergeSecretSpecs(withSecrets, env, store.Resolve)
	if err != nil {
		log.Fatal("Cannot resolve the secrets", "err", err)
	}

	ctx := context.Background()
	if len(specs) > 0 {
		secrets, err := store.Values(ctx, specs)
		if err != nil {
			log.Fatal("Failed to fetch the secrets", "provider", store.Provider, "err", err)
		}
		maps.Copy(values, secrets)
	}
	maps.Copy(values, personalValues(ctx, store))
	return values
}

// commandEnviron returns the environment of the command: base, then each
// variable of values. A variable of values replaces the one of base with the
// same name, and the result has one entry for each name.
func commandEnviron(base []string, values map[string]string) []string {
	out := make([]string, 0, len(base)+len(values))
	for _, entry := range base {
		name, _, _ := strings.Cut(entry, "=")
		if _, replaced := values[name]; !replaced {
			out = append(out, entry)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		out = append(out, name+"="+values[name])
	}
	return out
}

// resolveCommand returns the path of the executable of the command. It
// searches the PATH of environ, the environment that the command gets, and
// not the PATH of the ops process: a value of the unit or of the personal
// secret can set PATH, and env(1) finds the command with the new value. A name
// with a slash is a path, and no search is necessary. As exec.LookPath, the
// search skips an entry of PATH that is not an absolute path.
func resolveCommand(name string, environ []string) (string, error) {
	if strings.ContainsRune(name, filepath.Separator) {
		return exec.LookPath(name)
	}
	path, ok := "", false
	for _, entry := range environ {
		if value, found := strings.CutPrefix(entry, "PATH="); found {
			path, ok = value, true
		}
	}
	if !ok {
		return exec.LookPath(name)
	}
	for _, dir := range filepath.SplitList(path) {
		if !filepath.IsAbs(dir) {
			continue
		}
		// A path with a separator makes exec.LookPath check this file only.
		if found, err := exec.LookPath(filepath.Join(dir, name)); err == nil {
			return found, nil
		}
	}
	return "", fmt.Errorf("%q: %w", name, exec.ErrNotFound)
}

// execCommand replaces the ops process with the command, so the command gets
// the terminal and the signals of the caller, and its exit code is the exit
// code that the caller sees. It returns only when it stops the process.
func execCommand(command []string, environ []string) {
	path, err := resolveCommand(command[0], environ)
	if err != nil {
		log.Fatal("The command does not exist or is not executable", "command", command[0])
	}
	if err := syscall.Exec(path, command, environ); err != nil {
		log.Fatal("Failed to start the command", "command", command[0], "err", err)
	}
}
