package deploy

import (
	"ops/pkg/config"
	"ops/pkg/werf"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

var WerfCommand = &cobra.Command{
	Use:   "werf",
	Short: "Encapsulates the execution of complex Werf commands for simpler usage",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		requireWerf(cfg, "ops deploy werf")

		opts := werfOptions(cmd)
		opts.Command, _ = cmd.Flags().GetString("command")
		if opts.Env == "" {
			opts.Env = cfg.Env
		}
		runWerf(cfg, opts)
	},
}

// PlanCommand is "ops plan".
var PlanCommand = &cobra.Command{
	Use:   "plan",
	Short: "Show what a deployment would change in the cluster (werf backend only)",
	Long: `Run "werf plan": compare the chart with the resources of the cluster.

The command changes nothing in the cluster. It builds the images and pushes
them to the registry, because the chart needs their tags. "ops render" prints
the chart and builds nothing.`,
	Example: `  ops plan --env stage
  ops plan --env stage --service api --service worker`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		requireWerf(cfg, "ops plan")
		opts := werfOptions(cmd)
		opts.Command, opts.Env = "plan", requireEnv(cmd)
		runWerf(cfg, opts)
	},
}

func requireWerf(cfg *config.OpsConfig, command string) {
	if cfg.DeploymentProvider() != "werf" {
		log.Fatal(command+" supports the werf backend only", "deployment", cfg.DeploymentProvider())
	}
}

// runWerf runs one werf command. An empty repo becomes the image repository
// of the config for the environment.
func runWerf(cfg *config.OpsConfig, opts werf.Options) {
	if err := checkEnv(opts.Env); err != nil {
		log.Fatal(err.Error())
	}
	cfg, err := cfg.ForEnv(opts.Env)
	if err != nil {
		log.Fatal("No AWS account for this environment. Add it to aws.accounts in the ops config.", "env", opts.Env, "err", err)
	}
	if opts.Repo == "" {
		opts.Repo = cfg.WerfRepo(opts.Env)
	}
	switch opts.Command {
	case "converge", "dismiss", "plan":
		opts.Context = kubeContext(cfg, opts.Env)
	}

	if err := werf.Run(cfg.Werf, opts); err != nil {
		log.Fatal("Failed to execute Werf command", "err", err)
	}
}

// kubeContext returns the context of the config for env. Without one, the
// command uses the current context of the machine, which can be any cluster.
func kubeContext(cfg *config.OpsConfig, env string) string {
	context := cfg.K8s.ContextFor(env)
	if context == "" {
		log.Warn("k8s.context is not set in the ops config: the command uses the current kube config context")
	}
	return context
}

// werfOptions reads the flags that the werf commands share.
func werfOptions(cmd *cobra.Command) werf.Options {
	env, _ := cmd.Flags().GetString("env")
	repo, _ := cmd.Flags().GetString("repo")
	tag, _ := cmd.Flags().GetString("tag")
	services, _ := cmd.Flags().GetStringSlice("service")
	return werf.Options{Env: env, Repo: repo, Tag: tag, Services: services}
}

func addWerfFlags(cmd *cobra.Command) {
	cmd.Flags().StringP("repo", "r", "", "Container image repository (werf backend; defaults to the repository of the config)")
	cmd.Flags().StringSliceP("service", "s", nil, "Image name of werf.yaml to build and roll out; repeat for more (werf backend, werf v3; defaults to all)")
}

func init() {
	WerfCommand.Flags().StringP("command", "c", "", "Werf command to execute")
	for _, cmd := range []*cobra.Command{WerfCommand, PlanCommand} {
		cmd.Flags().StringP("env", "e", "", "Target environment")
		cmd.Flags().StringP("tag", "t", "", "Additional image tag: <image>-<tag>. For export, the full destination")
		addWerfFlags(cmd)
	}
	_ = PlanCommand.MarkFlagRequired("env")
}
