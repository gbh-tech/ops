package ecs

import (
	pkgapp "ops/pkg/app"
	"ops/pkg/config"
	pkgecs "ops/pkg/ecs"
	"time"

	"github.com/spf13/cobra"
)

const (
	appUsage = "App name: subdirectory in mono-repo (apps/{app}/), or ECS name override in single-repo"
	envUsage = "Target environment"
)

// TopLevelCommands returns the ECS commands that the root command registers
// ("ops render", "ops status", ...). "deploy" is not in the list: cmd/deploy
// owns "ops deploy", which selects the backend. The secrets list is not in
// the list: cmd/secrets owns "ops secrets list".
func TopLevelCommands() []*cobra.Command {
	return []*cobra.Command{
		ecsRenderCmd,
		ecsStatusCmd,
		ecsWaitCmd,
		ecsRollbackCmd,
		ecsDbMigrateCmd,
		ecsScheduleRunCmd,
		ecsRunCmd,
		ecsCleanupCmd,
		ecsLogsCmd,
		ecsVarsCmd,
		ecsPortForwardCmd,
		ecsDbProxyCmd,
	}
}

// addCommandFlags registers the flags that are specific to one command.
func addCommandFlags(c *cobra.Command) {
	switch c.Name() {
	case "render":
		c.Flags().StringP("tag", "t", "", "Container image tag (defaults to the env name, e.g. \"stage\")")
	case "cleanup":
		c.Flags().Int("keep", 0, "Number of task definition revisions to keep (overrides ecs.cleanup_keep; defaults to 5)")
	case "logs":
		c.Flags().Duration("since", 10*time.Minute, "Show logs since this duration ago")
	case "run":
		c.Flags().StringP("command", "c", "", "Command to execute inside the container, as one string; the alternative to the arguments after --")
		c.Flags().StringP("shell", "s", "/bin/sh", "Shell binary to open inside the container when the command is invoked as 'shell' (e.g. /bin/bash)")
	case "vars":
		c.Flags().StringP("format", "f", "table", "Output format: table | dotenv")
		c.Flags().StringP("output", "o", "", `Output destination for dotenv format: file path, or "-" to write to stdout (default: {apps_dir}/{app}/.env, or .env in single-repo mode)`)
	case "port-forward", "db-proxy":
		addPortForwardFlags(c)
	}
}

// AddDeployFlags registers the flags of the ECS deploy on a command of
// another package ("ops deploy").
func AddDeployFlags(c *cobra.Command) {
	c.Flags().StringP("app", "a", "", appUsage)
	c.Flags().StringP("env", "e", "", envUsage)
	_ = c.MarkFlagRequired("env")
	c.Flags().StringP("tag", "t", "", "Container image tag (defaults to the env name, e.g. \"stage\")")
	c.Flags().Bool("skip-migrations", false, "Skip configured database migrations before updating the ECS service")
}

// SecretsListCommand returns the "list" subcommand of "ops secrets". The
// --env flag comes from the persistent flag of the "ops secrets" group.
func SecretsListCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "list",
		Short: secretsListShort,
		Args:  cobra.NoArgs,
		Run:   runSecretsList,
	}
	c.Flags().StringP("app", "a", "", appUsage)
	return c
}

// LoadAppForSecrets loads the ops config and the app config for the commands
// of the "ops secrets" group. It stops the process when the config is not an
// ECS config on AWS, or when the app config is not valid.
func LoadAppForSecrets(app, env, appConfigOverride string) (*config.OpsConfig, pkgapp.AppConfig, pkgecs.MergedConfig) {
	appCfg, merged := loadAppForInspect(app, env, appConfigOverride)
	return config.LoadConfigFor(env), appCfg, merged
}
