package secrets

import (
	"context"
	"fmt"
	"os"

	ecscmd "ops/cmd/ecs"
	"ops/pkg/secretstore"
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
each value from the secret provider: AWS Secrets Manager, or 1Password when
the ops config sets "secrets.provider: 1password". It does not read
[global.secrets], which the deployed environments share. The command stops when the app config has no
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
		store, err := secretstore.ForConfig(cfg)
		if err != nil {
			log.Fatal("Invalid secrets config", "err", err)
		}
		specs, err := store.Resolve(appCfg, env, merged.SecretsName)
		if err != nil {
			log.Fatal("Cannot resolve the secrets to export", "env", env, "err", err)
		}

		values, err := store.Values(context.Background(), specs)
		if err != nil {
			log.Fatal("Failed to fetch the secrets", "env", env, "provider", store.Provider, "err", err)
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
