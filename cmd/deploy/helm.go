package deploy

import (
	"ops/pkg/config"
	"ops/pkg/helm"
	"slices"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

// helmUnusedFlags are the flags of the other backends. The version of the
// chart comes from the config, so --tag has no effect.
var helmUnusedFlags = slices.Concat(ecsOnlyDeployFlags, werfOnlyDeployFlags, []string{"tag"})

func runHelm(cfg *config.OpsConfig, app string, cmd *cobra.Command, command string) {
	requireNoFlags(cmd, "helm", unusedFlags(helmUnusedFlags, app))
	env := requireEnv(cmd)
	if app == "" && cfg.Helm.Chart == "" {
		log.Fatal("helm.chart is not set in the ops config; name an app with --app", "apps", cfg.AppNames())
	}
	opts := helm.Options{Command: command, Context: cfg.K8s.ContextFor(env)}
	if err := helm.Run(cfg.HelmFor(env), opts); err != nil {
		log.Fatal("Failed to execute Helm command", "err", err)
	}
}
