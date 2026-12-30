package deploy

import (
	"errors"
	configcmd "ops/cmd/config"
	ecscmd "ops/cmd/ecs"
	"ops/pkg/config"
	"ops/pkg/helm"
	"ops/pkg/werf"
	"slices"
	"strings"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

// Flags of "ops deploy" that only one backend uses.
var (
	// app and app-config also apply to a helm or a werf app: see unusedFlags.
	ecsOnlyDeployFlags  = []string{"app", "skip-migrations", "app-config"}
	werfOnlyDeployFlags = []string{"repo", "service"}
)

// Command is "ops deploy". It deploys with the deployment backend that the
// config selects. The werf subcommand stays for the werf commands that have
// no top-level command.
var Command = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy with the deployment backend of the config (ecs, werf or helm)",
	Long: `Deploy to an environment with the deployment backend that .ops/config.yaml
selects (see "ops config").

  ecs   registers the task definition of the app, runs the configured
        migrations and updates the ECS service
  werf  runs "werf converge"
  helm  runs "helm upgrade --install" for the chart of the helm section

In a mono-repo, --app names an app with its own deploy/config.toml. That file
can select another backend with "deployment", and has the [global.helm] or
[global.werf] settings of the app. Without --app, helm and werf deploy the one
release of .ops/config.yaml.

--skip-migrations applies to the ecs backend only. --repo and --service apply to
the werf backend only. The helm backend uses --env, --app and --app-config only.
A flag that the active backend does not use stops the command.

With the werf backend, --tag adds the tag <image>-<tag> to each image. --service
needs a chart that keeps the running image of the other services.`,
	Example: `  # ECS
  ops deploy --app my-app --env stage --tag v1.2.3

  # werf and helm
  ops deploy --env stage
  ops deploy --app loki --env shared

  # werf
  ops deploy --env stage --service api --service worker`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		env := requireEnv(cmd)
		cfg, app := configcmd.EnterApp(cmd, env)

		switch backend := cfg.DeploymentProvider(); backend {
		case "ecs":
			requireNoFlags(cmd, backend, werfOnlyDeployFlags)
			if app != "" {
				config.SelectDeployment(backend)
			}
			ecscmd.RunDeploy(cmd, args)
		case "werf":
			requireNoFlags(cmd, backend, unusedFlags(ecsOnlyDeployFlags, app))
			opts := werfOptions(cmd)
			opts.Command, opts.Env = "converge", env
			runWerf(cfg, opts)
		case "helm":
			runHelm(cfg, app, cmd, helm.Deploy)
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

// unusedFlags removes the flags that select an app from names when the command
// has an app.
func unusedFlags(names []string, app string) []string {
	if app == "" {
		return names
	}
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return name == "app" || name == "app-config"
	})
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

// UseBackends makes a command of the ecs backend use the backend of the config,
// or of the app that --app names. The render command also runs with werf and
// helm, and the logs command with werf. The other commands stop for an app of
// another backend.
func UseBackends(c *cobra.Command) {
	ecsRun := c.Run
	name := c.Name()
	if name == "logs" {
		c.Short = "Print recent logs of an ECS service or a Kubernetes Deployment"
	}

	c.Run = func(cmd *cobra.Command, args []string) {
		general := config.LoadConfig()
		backend := general.DeploymentProvider()
		if name == "logs" && backend == "werf" {
			// The name is a Kubernetes Deployment here, not an app.
			requireNoFlags(cmd, "werf", []string{"app-config"})
			werfLogs(general, cmd)
			return
		}

		env, _ := cmd.Flags().GetString("env")
		named, _ := cmd.Flags().GetString("app")
		file, _ := cmd.Flags().GetString("app-config")
		isApp := general.IsMonoRepo() && (file != "" || slices.Contains(general.AppNames(), named))
		if name != "render" && (backend == "werf" || backend == "helm") && !isApp {
			// Only an app can select the ecs backend here.
			if name == "logs" {
				log.Fatal("ops logs does not support the helm backend")
			}
			ecsRun(cmd, args)
			return
		}

		cfg, app := configcmd.EnterApp(cmd, env)
		backend = cfg.DeploymentProvider()
		switch {
		case name == "render" && backend == "werf":
			requireNoFlags(cmd, backend, unusedFlags([]string{"app", "tag", "app-config"}, app))
			runWerf(cfg, werf.Options{Command: "render", Env: requireEnv(cmd)})
		case name == "render" && backend == "helm":
			runHelm(cfg, app, cmd, helm.Render)
		case app != "" && (backend == "werf" || backend == "helm"):
			log.Fatal("ops "+name+" does not support the backend of this app", "app", app, "deployment", backend)
		default:
			if app != "" {
				config.SelectDeployment(backend)
			}
			ecsRun(cmd, args)
		}
	}
}

func init() {
	ecscmd.AddDeployFlags(Command)
	addWerfFlags(Command)

	Command.AddCommand(WerfCommand)
}
