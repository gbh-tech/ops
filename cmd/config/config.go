// Package config provides the persistent --provider / --deployment flags
// and the `ops config` command for inspecting which providers and settings
// are active for the current invocation.
package config

import (
	pkgconfig "ops/pkg/config"
	"ops/pkg/utils"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"charm.land/log/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// RegisterGlobalFlags wires the persistent --provider, --deployment, and
// --app-config flags onto the given (root) command and binds provider /
// deployment to the matching top-level viper keys. When supplied at
// invocation time they override `provider:` / `deployment:` from
// .ops/config.yaml.
//
// Kept as an exported function so the root command (and tests) can attach
// the flags without depending on this package's command tree wiring.
func RegisterGlobalFlags(cmd *cobra.Command) {
	cmd.PersistentFlags().String(
		"provider",
		"",
		"Active cloud provider (aws|azure); overrides provider in config",
	)
	cmd.PersistentFlags().String(
		"deployment",
		"",
		"Active deployment tool (ecs|werf|helm); overrides deployment in config",
	)
	cmd.PersistentFlags().StringP(
		"app-config",
		"g",
		"",
		"Override app config file (basename, subpath under deploy/, or full relative path)",
	)
	_ = viper.BindPFlag("provider", cmd.PersistentFlags().Lookup("provider"))
	_ = viper.BindPFlag("deployment", cmd.PersistentFlags().Lookup("deployment"))
}

// Command is the "ops config" command. It loads the config (applying
// inference and any --provider / --deployment overrides) and pretty-prints
// the resolved settings so users can verify which providers are active
// before running a deploy / push / etc.
var Command = &cobra.Command{
	Use:   "config",
	Short: "Print the resolved active providers and derived settings",
	Long: `Print the resolved active settings for the current invocation.

This is useful for confirming which cloud / deployment provider is in
effect, what the derived registry URL and ARN prefixes look like, and
which environment / apps_dir will be used. Honours --provider and
--deployment overrides.

With aws.accounts (one AWS account per environment), pass --env to see the
account, the ARNs and the registry URL of that environment.`,
	Example: `  ops config
  ops config --env production`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg := pkgconfig.LoadConfig()
		env, _ := cmd.Flags().GetString("env")
		if env != "" {
			scoped, err := cfg.ForEnv(env)
			if err != nil {
				log.Fatal("No AWS account for this environment. Add it to aws.accounts in the ops config.", "env", env, "err", err)
			}
			cfg = scoped
		} else {
			env = cfg.Env
		}
		perEnv := func(v string) string {
			if cfg.AWS.HasAccounts() && cfg.AWS.AccountId == "" && !strings.HasPrefix(v, "arn:") {
				return "- (pass --env)"
			}
			return utils.OrDash(v)
		}

		registryURL := cfg.RegistryURL()
		if registryURL == "" {
			registryURL = perEnv("")
		}

		rows := [][]string{
			{"env", utils.OrDash(env)},
			{"repo_mode", repoModeOrDefault(cfg)},
			{"apps_dir", cfg.AppsDirPath()},
			{"provider", cfg.CloudProvider()},
			{"deployment", cfg.DeploymentProvider()},
			{"registry.type", cfg.RegistryType()},
			{"registry.url", registryURL},
			{"registry.repository", cfg.RegistryRepository()},
		}

		switch cfg.CloudProvider() {
		case "aws":
			if cfg.Registry.AccountId != "" {
				rows = append(rows, []string{"registry.account_id", cfg.Registry.AccountId})
			}
			if cfg.AWS.HasAccounts() {
				envs := make([]string, 0, len(cfg.AWS.Accounts))
				for name := range cfg.AWS.Accounts {
					envs = append(envs, name)
				}
				sort.Strings(envs)
				for _, name := range envs {
					rows = append(rows, []string{"aws.accounts." + name, cfg.AWS.Accounts[name]})
				}
			}
			rows = append(rows,
				[]string{"aws.account_id", perEnv(cfg.AWS.AccountId)},
				[]string{"aws.region", cfg.AWS.Region},
				[]string{"aws.profile", utils.OrDash(cfg.AWS.Profile)},
			)
		case "azure":
			rows = append(rows,
				[]string{"azure.location", cfg.Azure.Location},
				[]string{"azure.resource_group", cfg.Azure.ResourceGroup},
				[]string{"azure.subscription_id", utils.OrDash(cfg.Azure.SubscriptionID)},
			)
		}

		switch cfg.DeploymentProvider() {
		case "ecs":
			rows = append(rows,
				[]string{"ecs.cluster", cfg.ECS.Cluster},
				[]string{"ecs.capacity_provider", utils.OrDash(cfg.ECS.CapacityProvider)},
				[]string{"ecs.execution_role", perEnv(cfg.ECS.ResolvedExecutionRole(cfg.AWS))},
				[]string{"ecs.task_role", perEnv(cfg.ECS.ResolvedTaskRole(cfg.AWS))},
				[]string{"ecs.secret_arn_prefix", perEnv(cfg.ECS.ResolvedSecretArnPrefix(cfg.AWS))},
			)
		case "werf":
			rows = append(rows,
				[]string{"werf.services", utils.JoinOrDash(cfg.Werf.Services)},
				[]string{"werf.repo", utils.OrDash(cfg.WerfRepo(env))},
				[]string{"k8s.context", utils.OrDash(cfg.K8s.ContextFor(env))},
			)
		case "helm":
			h := cfg.HelmFor(env)
			rows = append(rows,
				[]string{"helm.repository", utils.OrDash(h.Repository)},
				[]string{"helm.chart", utils.OrDash(h.Chart)},
				[]string{"helm.version", utils.OrDash(h.Version)},
				[]string{"helm.release", utils.OrDash(h.Release)},
				[]string{"helm.namespace", utils.OrDash(h.Namespace)},
				[]string{"helm.values_files", utils.JoinOrDash(h.ValuesFiles)},
				[]string{"helm.secrets_files", utils.JoinOrDash(h.SecretsFiles)},
				[]string{"helm.secrets_format", h.SecretsFormat},
				[]string{"k8s.context", utils.OrDash(cfg.K8s.ContextFor(env))},
			)
		}

		keyStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99"))
		t := table.New().
			Border(lipgloss.RoundedBorder()).
			BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
			Headers("Setting", "Value").
			StyleFunc(func(_, col int) lipgloss.Style {
				if col == 0 {
					return keyStyle
				}
				return lipgloss.NewStyle()
			}).
			Rows(rows...)

		if _, err := lipgloss.Println(t); err != nil {
			log.Fatal("Failed to render config", "err", err)
		}
	},
}

func init() {
	Command.Flags().StringP("env", "e", "", "Show the settings of this environment (its account, with aws.accounts)")
}

func repoModeOrDefault(c *pkgconfig.OpsConfig) string {
	if c.RepoMode == "" {
		return "mono (default)"
	}
	return c.RepoMode
}
