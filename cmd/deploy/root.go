package deploy

import (
	"errors"
	ecscmd "ops/cmd/ecs"
	"ops/pkg/config"
	"ops/pkg/werf"
	"strings"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

// Flags of "ops deploy" that only one backend uses.
var (
	ecsOnlyDeployFlags  = []string{"app", "skip-migrations", "app-config"}
	werfOnlyDeployFlags = []string{"repo", "service"}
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

--app, --skip-migrations and --app-config apply to the ecs backend only. --repo
and --service apply to the werf backend only. A flag that the active backend
does not use stops the command.

With the werf backend, --tag adds the tag <image>-<tag> to each image, and
--service builds and rolls out only the named images. werf still applies all
the resources of the chart, so the chart must keep the running image of the
other services.`,
	Example: `  # ECS
  ops deploy --app my-app --env stage --tag v1.2.3

  # werf
  ops deploy --env stage
  ops deploy --env stage --service api --service worker`,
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
			opts := werfOptions(cmd)
			opts.Command, opts.Env = "converge", env
			runWerf(cfg, opts)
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
// backend: when the config selects werf, the command runs werfRun and
// rejects the flags in ecsOnlyFlags. With any other backend the command does
// not change.
func UseBackend(c *cobra.Command, werfRun func(*config.OpsConfig, *cobra.Command), ecsOnlyFlags []string) {
	ecsRun := c.Run
	c.Run = func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		if cfg.DeploymentProvider() != "werf" {
			ecsRun(cmd, args)
			return
		}
		requireNoFlags(cmd, "werf", ecsOnlyFlags)
		werfRun(cfg, cmd)
	}
}

// UseBackends connects the top-level ECS commands that also support werf.
func UseBackends(c *cobra.Command) {
	switch c.Name() {
	case "render":
		UseBackend(c, func(cfg *config.OpsConfig, cmd *cobra.Command) {
			runWerf(cfg, werf.Options{Command: "render", Env: requireEnv(cmd)})
		}, []string{"app", "tag", "app-config"})
	case "logs":
		c.Short = "Print recent logs of an ECS service or a Kubernetes Deployment"
		c.Long = `Print the recent logs of an app.

  ecs   reads the CloudWatch logs of the ECS service
  werf  runs "kubectl logs" for one pod of the Deployment that --app names`
		UseBackend(c, werfLogs, []string{"app-config"})
	}
}

func init() {
	ecscmd.AddDeployFlags(Command)
	addWerfFlags(Command)

	Command.AddCommand(WerfCommand)
}
