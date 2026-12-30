package deploy

import (
	configcmd "ops/cmd/config"
	"ops/pkg/werf"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

// DestroyCommand is "ops destroy".
var DestroyCommand = &cobra.Command{
	Use:   "destroy",
	Short: "Remove the release of an environment (werf backend only)",
	Long: `Remove what "ops deploy" created in an environment.

  werf  runs "werf dismiss"
  ecs   not supported: "ops deploy" updates an ECS service that exists and
        does not create it, so ops has nothing to remove
  helm  not supported: use "helm uninstall"`,
	Example: `  ops destroy --env stage
  ops destroy --app gateway --env shared`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		// An empty --env must not fall back to the default environment of
		// the config: the command removes a release.
		env := requireEnv(cmd)
		cfg, _ := configcmd.EnterApp(cmd, env)

		switch backend := cfg.DeploymentProvider(); backend {
		case "werf":
			runWerf(cfg, werf.Options{Command: "dismiss", Env: env})
		case "helm":
			log.Fatal("ops destroy does not support the helm backend; remove the release with \"helm uninstall\"")
		default:
			log.Fatal(
				"ops destroy supports the werf backend only; ops deploy updates an ECS service that exists and does not create it",
				"deployment", backend,
			)
		}
	},
}

func init() {
	DestroyCommand.Flags().StringP("env", "e", "", "Target environment")
	DestroyCommand.Flags().StringP("app", "a", "", appUsage)
	_ = DestroyCommand.MarkFlagRequired("env")
}
