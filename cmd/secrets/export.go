package secrets

import (
	"context"
	"fmt"
	"os"

	ecscmd "ops/cmd/ecs"
	pkgapp "ops/pkg/app"
	pkgaws "ops/pkg/aws"
	"ops/pkg/shellenv"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

var exportCommand = &cobra.Command{
	Use:   "export",
	Short: "Print the secrets of an environment as shell export statements, to load with eval",
	Long: `Print the secrets of an environment as "export NAME='value'" lines.

Load the values into the current shell with eval:

  eval "$(ops secrets export --env local --app api)"

The command reads the [<env>.secrets] section of the app config and fetches
each value from AWS Secrets Manager. It does not read [global.secrets], which
the deployed environments share. The command stops when the app config has no
[<env>] section or the section declares no secrets.

On an error the command prints nothing on stdout and exits with a non-zero
status, so eval never loads a partial set of variables. When stdout is a
terminal the command prints the variable names only, never the values.`,
	Example: `  eval "$(ops secrets export --env local --app api)"
  eval "$(ops secret export -e local)"`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		app, _ := cmd.Flags().GetString("app")
		env := requireEnv(cmd)
		appConfigOverride, _ := cmd.Flags().GetString("app-config")

		cfg, appCfg, merged := ecscmd.LoadAppForSecrets(app, env, appConfigOverride)
		arnPrefix := cfg.ECS.ResolvedSecretArnPrefix(cfg.AWS)
		specs, err := pkgapp.ResolveEnvSecretSpecs(appCfg, env, merged.SecretsName, arnPrefix)
		if err != nil {
			log.Fatal("Cannot resolve the secrets to export", "env", env, "err", err)
		}

		// A read goes to the region of the secret: the region of its ARN,
		// or the region of the ARN prefix for a secret that a name
		// identifies. ecs.secret_arn_prefix can name another region than
		// aws.region.
		region := pkgaws.ArnRegion(arnPrefix)
		if region == "" {
			region = cfg.AWS.Region
		}
		ctx := context.Background()
		reader := pkgaws.NewSecretReader(region, cfg.AWS.Profile)
		values, err := collectSecretValues(specs, func(secretID string, keys []string) (map[string]string, error) {
			return reader.FetchKeys(ctx, secretID, keys)
		})
		if err != nil {
			log.Fatal("Failed to fetch the secrets", "env", env, "err", err)
		}

		script, err := shellenv.Exports(values)
		if err != nil {
			log.Fatal("Cannot export the secrets", "env", env, "err", err)
		}

		if isTerminal(os.Stdout) {
			log.Warn("stdout is a terminal: ops prints the variable names only. Load the values with eval \"$(ops secrets export ...)\"")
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

// secretFetcher returns the value of each key in keys from one secret.
type secretFetcher func(secretID string, keys []string) (map[string]string, error)

// collectSecretValues fetches the value of each spec and returns a map of
// variable name to value. It calls fetch one time per secret, in the order of
// the first spec that uses the secret. It returns the first error, and no
// values.
func collectSecretValues(specs []pkgapp.EnvSecretSpec, fetch secretFetcher) (map[string]string, error) {
	order := []string{}
	keysBySecret := map[string][]string{}
	for _, spec := range specs {
		if _, seen := keysBySecret[spec.SecretID]; !seen {
			order = append(order, spec.SecretID)
		}
		keysBySecret[spec.SecretID] = append(keysBySecret[spec.SecretID], spec.JSONKey)
	}

	fetched := make(map[string]map[string]string, len(order))
	for _, secretID := range order {
		values, err := fetch(secretID, keysBySecret[secretID])
		if err != nil {
			return nil, err
		}
		fetched[secretID] = values
	}

	out := make(map[string]string, len(specs))
	for _, spec := range specs {
		value, ok := fetched[spec.SecretID][spec.JSONKey]
		if !ok {
			return nil, fmt.Errorf("key %q not found in secret %s", spec.JSONKey, spec.SecretID)
		}
		out[spec.Name] = value
	}
	return out, nil
}

// isTerminal reports whether f is a character device, such as an interactive
// terminal. A pipe, a file, and a command substitution are not.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func init() {
	exportCommand.Flags().StringP(
		"app", "a", "",
		"App name: subdirectory in mono-repo (apps/{app}/); optional in single-repo mode",
	)
}
