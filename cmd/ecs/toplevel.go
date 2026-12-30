package ecs

import (
	pkgapp "ops/pkg/app"
	"ops/pkg/config"
	pkgecs "ops/pkg/ecs"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	appUsage = "App name: subdirectory in mono-repo (apps/{app}/), or ECS name override in single-repo"
	envUsage = "Target environment"
)

// movedCommands lists the "ops ecs" subcommands that also exist at the top
// level ("ops render", "ops status", ...). "deploy" is not in the list:
// cmd/deploy owns "ops deploy", which selects the backend. "secrets" is not
// in the list: its new name is "ops secrets list", which cmd/secrets owns.
func movedCommands() []*cobra.Command {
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

// TopLevelCommands returns a second instance of each moved subcommand, for
// registration on the root command. A Cobra command has one parent, so the
// root command cannot reuse the instances that "ops ecs" owns. Each instance
// has the same handler and the same flags as its "ops ecs" twin.
func TopLevelCommands() []*cobra.Command {
	moved := movedCommands()
	out := make([]*cobra.Command, 0, len(moved))
	for _, src := range moved {
		c := &cobra.Command{
			Use:     src.Use,
			Aliases: src.Aliases,
			Short:   src.Short,
			Long:    topLevelText(src.Long),
			Example: topLevelText(src.Example),
			Args:    src.Args,
			Run:     src.Run,
		}
		c.Flags().StringP("app", "a", "", appUsage)
		c.Flags().StringP("env", "e", "", envUsage)
		_ = c.MarkFlagRequired("env")
		addCommandFlags(c)
		out = append(out, c)
	}
	return out
}

// topLevelText rewrites the examples in a help text to the top-level form.
func topLevelText(s string) string {
	return strings.ReplaceAll(s, "ops ecs ", "ops ")
}

// addCommandFlags registers the flags that are specific to one subcommand.
// Both the "ops ecs" instance and the top-level instance go through it, so
// the two cannot drift apart.
func addCommandFlags(c *cobra.Command) {
	switch c.Name() {
	case "deploy":
		c.Flags().StringP("tag", "t", "", "Container image tag (defaults to the env name, e.g. \"stage\")")
		c.Flags().Bool("skip-migrations", false, "Skip configured database migrations before updating the ECS service")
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

// RunDeploy runs the ECS deploy with the flags of cmd, which must have the
// flags that AddDeployFlags registers.
func RunDeploy(cmd *cobra.Command, args []string) {
	ecsDeployCmd.Run(cmd, args)
}

// SecretsListCommand returns the "list" subcommand of "ops secrets". It has
// the handler and the output of "ops ecs secrets". The --env flag comes from
// the persistent flag of the "ops secrets" group.
func SecretsListCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "list",
		Short: ecsSecretsCmd.Short,
		Args:  cobra.NoArgs,
		Run:   ecsSecretsCmd.Run,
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
