package deploy

import (
	"errors"
	configcmd "ops/cmd/config"
	"ops/pkg/config"
	"ops/pkg/helm"
	"ops/pkg/werf"
	"slices"
	"strings"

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

var PlanCommand = &cobra.Command{
	Use:   "plan",
	Short: "Show what a deployment would change in the cluster (werf and helm backends)",
	Long: `Compare a deployment with the cluster. It changes nothing in the cluster.

  werf  runs "werf plan", which builds the images and pushes them to the registry
  helm  runs "helm diff upgrade" and hides the values of each Secret. It needs
        the plugin helm-diff 3.15.1 or later`,
	Example: `  ops plan --env stage
  ops plan --app loki --env shared
  ops plan --env stage --service api --service worker`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		env := requireEnv(cmd)
		cfg, app := configcmd.EnterApp(cmd, env)
		if cfg.DeploymentProvider() == "helm" {
			runHelm(cfg, app, cmd, helm.Plan)
			return
		}
		requireWerf(cfg, "ops plan")
		opts := werfOptions(cmd)
		opts.Command, opts.Env = "plan", env
		runWerf(cfg, opts)
	},
}

const appUsage = "App name: a directory with deploy/config.toml in a mono-repo; without it, the release of the ops config"

func requireWerf(cfg *config.OpsConfig, command string) {
	if cfg.DeploymentProvider() != "werf" {
		log.Fatal(command+" does not support the active deployment backend", "deployment", cfg.DeploymentProvider())
	}
}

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

func kubeContext(cfg *config.OpsConfig, env string) string {
	context := cfg.K8s.ContextFor(env)
	if context == "" {
		log.Warn("k8s.context is not set in the ops config: the command uses the current kube config context")
	}
	return context
}

func werfOptions(cmd *cobra.Command) werf.Options {
	env, _ := cmd.Flags().GetString("env")
	repo, _ := cmd.Flags().GetString("repo")
	tag, _ := cmd.Flags().GetString("tag")
	services, _ := cmd.Flags().GetStringSlice("service")
	if err := checkServices(cmd.Flags().Changed("service"), services); err != nil {
		log.Fatal(err.Error())
	}
	return werf.Options{Env: env, Repo: repo, Tag: tag, Services: services}
}

// checkServices stops on an empty --service, for example from an unset
// variable in a script: werf would deploy all the services.
func checkServices(set bool, services []string) error {
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	if set && (len(services) == 0 || slices.ContainsFunc(services, blank)) {
		return errors.New("--service must name an image; its value is empty")
	}
	return nil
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
	PlanCommand.Flags().StringP("app", "a", "", appUsage)
	_ = PlanCommand.MarkFlagRequired("env")
}
