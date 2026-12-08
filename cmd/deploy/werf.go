package deploy

import (
	"ops/pkg/config"
	"ops/pkg/utils"
	"ops/pkg/werf"
	"slices"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

var WerfCommand = &cobra.Command{
	Use:   "werf",
	Short: "Encapsulates the execution of complex Werf commands for simpler usage",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		opts := werfCommandFlags(cmd)

		if cfg.DeploymentProvider() != "werf" {
			log.Fatal(
				"Please select werf as the deployment provider first.",
				"deploymentProvider",
				cfg.DeploymentProvider(),
			)
		}

		runWerf(cfg, opts.Command, opts.Env, opts.Repo)
	},
}

// werfCommands returns every werf command that ops can run.
func werfCommands() []string {
	return append(slices.Clone(werf.CommandsWithRepoList), werf.CommandsWithoutRepoList...)
}

// runWerf runs one werf command. An empty env becomes the default
// environment of the config. An empty repo becomes the registry repository
// of the config.
func runWerf(cfg *config.OpsConfig, command, env, repo string) {
	if !slices.Contains(werfCommands(), command) {
		log.Fatal("Unknown werf command", "command", command, "supported", werfCommands())
	}

	if env == "" {
		env = cfg.Env
	}
	scoped, err := cfg.ForEnv(env)
	if err != nil {
		log.Fatal("No AWS account for this environment. Add it to aws.accounts in the ops config.", "env", env, "err", err)
	}
	cfg = scoped

	if repo == "" {
		repo = utils.GetFullRegistryRepositoryURL(
			cfg.RegistryURL(),
			cfg.Env,
			cfg.Project,
		)
	}

	if slices.Contains(werf.CommandsWithRepoList, command) {
		if repo == "" {
			log.Fatal("Werf command requires --repo flag", "command", command)
		}

		werf.Command(cfg.Werf, &werf.CommandOptions{
			Command: command,
			Env:     env,
			Repo:    repo,
		})
		return
	}

	werf.CommandWithoutRepo(cfg.Werf, &werf.CommandNoRepoOptions{
		Command: command,
		Env:     env,
	})
}

func werfCommandFlags(cmd *cobra.Command) werf.CommandOptions {
	command, _ := cmd.Flags().GetString("command")
	env, _ := cmd.Flags().GetString("env")
	repo, _ := cmd.Flags().GetString("repo")

	return werf.CommandOptions{
		Command: command,
		Env:     env,
		Repo:    repo,
	}
}

func init() {
	WerfCommand.Flags().StringP(
		"command",
		"c",
		"",
		"Werf command to execute",
	)
	WerfCommand.Flags().StringP(
		"env",
		"e",
		"",
		"Werf environment as target",
	)
	WerfCommand.Flags().StringP(
		"repo",
		"r",
		"",
		"Container image registry",
	)
}
