package deploy

import (
	"errors"

	"ops/pkg/config"
	"ops/pkg/k8s"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

// RestartCommand is "ops restart".
var RestartCommand = &cobra.Command{
	Use:   "restart",
	Short: "Restart the pods of a Deployment without a new release (werf backend only)",
	Long: `Run "kubectl rollout restart" in the namespace <project>-<env>.

--app names one Kubernetes Deployment. --all restarts all the Deployments of
the namespace. One of the two is required.`,
	Example: `  ops restart --env stage --app worker
  ops restart --env stage --all`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		requireWerf(cfg, "ops restart")
		app, _ := cmd.Flags().GetString("app")
		all, _ := cmd.Flags().GetBool("all")
		if err := checkRestartTarget(app, all); err != nil {
			log.Fatal(err.Error())
		}
		runKubectl(k8s.RestartArgs(target(cfg, requireEnv(cmd)), app))
	},
}

func checkRestartTarget(app string, all bool) error {
	if (app != "") == all {
		return errors.New("use --app <deployment> or --all")
	}
	return nil
}

// werfLogs is "ops logs" on the werf backend.
func werfLogs(cfg *config.OpsConfig, cmd *cobra.Command) {
	app, _ := cmd.Flags().GetString("app")
	if app == "" {
		log.Fatal("--app must name a Kubernetes Deployment")
	}
	since, _ := cmd.Flags().GetDuration("since")
	runKubectl(k8s.LogsArgs(target(cfg, requireEnv(cmd)), app, since))
}

func target(cfg *config.OpsConfig, env string) k8s.Target {
	if cfg.Project == "" {
		log.Fatal("Set project in the ops config; the namespace is <project>-<env>")
	}
	return k8s.Target{Context: kubeContext(cfg, env), Namespace: cfg.Project + "-" + env}
}

func runKubectl(args []string) {
	if err := k8s.Kubectl(args); err != nil {
		log.Fatal("Failed to execute kubectl", "err", err)
	}
}

func init() {
	RestartCommand.Flags().StringP("env", "e", "", "Target environment")
	RestartCommand.Flags().StringP("app", "a", "", "Name of the Kubernetes Deployment")
	RestartCommand.Flags().Bool("all", false, "Restart all the Deployments of the environment")
	_ = RestartCommand.MarkFlagRequired("env")
}
