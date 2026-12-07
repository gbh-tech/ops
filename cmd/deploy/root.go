package deploy

import (
	"errors"
	ecscmd "ops/cmd/ecs"
	"ops/pkg/config"
	"strings"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

// Flags of "ops deploy" that only one backend uses.
var (
	ecsOnlyDeployFlags  = []string{"app", "tag", "skip-migrations", "app-config"}
	werfOnlyDeployFlags = []string{"repo"}
)

// Command is "ops deploy". It deploys with the deployment backend that the
// config selects. The werf subcommand stays for the werf commands that have
// no top-level command.
var Command = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy with the deployment backend of the config (ecs or werf)",
	Long: `Deploy to an environment with the deployment backend that .ops/config.yaml
selects (see "ops config").

  ecs   registers the task definition of the app, runs the configured
        migrations and updates the ECS service
  werf  runs "werf converge"

--app, --tag, --skip-migrations and --app-config apply to the ecs backend only.
--repo applies to the werf backend only. A flag that the active backend does not use
stops the command.`,
	Example: `  # ECS
  ops deploy --app my-app --env stage --tag v1.2.3

  # werf
  ops deploy --env stage`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		env := requireEnv(cmd)

		switch backend := cfg.DeploymentProvider(); backend {
		case "ecs":
			requireNoFlags(cmd, backend, werfOnlyDeployFlags)
			ecscmd.RunDeploy(cmd, args)
		case "werf":
			requireNoFlags(cmd, backend, ecsOnlyDeployFlags)
			repo, _ := cmd.Flags().GetString("repo")
			runWerf(cfg, "converge", env, repo)
		default:
			log.Fatal("ops deploy does not support the active deployment backend", "deployment", backend)
		}
	},
}

// checkEnv returns an error for an empty environment name. Cobra accepts
// --env "" for a required flag, and the werf backend would then use the
// default environment of the config. A script with an unset variable must
// not deploy to, or remove, an environment that it did not name.
func checkEnv(env string) error {
	if strings.TrimSpace(env) == "" {
		return errors.New("--env must name an environment; its value is empty")
	}
	return nil
}

// requireEnv returns the value of --env and stops the command when it is
// empty.
func requireEnv(cmd *cobra.Command) string {
	env, _ := cmd.Flags().GetString("env")
	if err := checkEnv(env); err != nil {
		log.Fatal(err.Error())
	}
	return env
}

// unsupportedFlags returns the flags in names that the user set.
func unsupportedFlags(changed func(name string) bool, names []string) []string {
	out := []string{}
	for _, name := range names {
		if changed(name) {
			out = append(out, "--"+name)
		}
	}
	return out
}

// requireNoFlags stops the command when the user set a flag that the active
// backend does not use. A flag that has no effect must not pass silently.
func requireNoFlags(cmd *cobra.Command, backend string, names []string) {
	set := unsupportedFlags(func(name string) bool {
		f := cmd.Flags().Lookup(name)
		return f != nil && f.Changed
	}, names)
	if len(set) > 0 {
		log.Fatal("The active deployment backend does not use these flags", "deployment", backend, "flags", set)
	}
}

// UseBackend makes a command of the ecs backend also run with the werf
// backend: when the config selects werf, the command runs werfCommand and
// rejects the flags in ecsOnlyFlags. With any other backend the command does
// not change.
func UseBackend(c *cobra.Command, werfCommand string, ecsOnlyFlags []string) {
	ecsRun := c.Run
	c.Run = func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		if cfg.DeploymentProvider() != "werf" {
			ecsRun(cmd, args)
			return
		}
		requireNoFlags(cmd, "werf", ecsOnlyFlags)
		runWerf(cfg, werfCommand, requireEnv(cmd), "")
	}
}

func init() {
	ecscmd.AddDeployFlags(Command)
	Command.Flags().StringP("repo", "r", "", "Container image registry (werf backend; defaults to the registry of the config)")

	Command.AddCommand(WerfCommand)
}
