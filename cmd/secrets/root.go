package secrets

import (
	ecscmd "ops/cmd/ecs"
	"ops/pkg/config"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

type secretsCommandOptions struct {
	Env  string
	Root bool
}

var Command = &cobra.Command{
	Use:     "secrets",
	Aliases: []string{"secret"},
	Short:   "List and export the secrets of an app, and encrypt or decrypt the werf secret files",
}

// requireWerfProvider fatals with a clear message when the deployment provider
// is not werf, since the secrets commands invoke the werf CLI directly.
func requireWerfProvider() *config.OpsConfig {
	cfg := config.LoadConfig()
	if cfg.DeploymentProvider() != "werf" {
		log.Fatal(
			"ops secrets requires the active deployment provider to be \"werf\"",
			"current", cfg.DeploymentProvider(),
		)
	}
	return cfg
}

func secretsCommandFlags(cmd *cobra.Command) secretsCommandOptions {
	envi, _ := cmd.Flags().GetString("env")
	root, _ := cmd.Flags().GetBool("root")

	return secretsCommandOptions{
		Env:  envi,
		Root: root,
	}
}

// requireEnv returns the value of --env and fatals when it is empty. The flag
// is a persistent flag of the group, and "encrypt" and "decrypt" accept
// --root in its place, so Cobra cannot mark it as required.
func requireEnv(cmd *cobra.Command) string {
	env, _ := cmd.Flags().GetString("env")
	if env == "" {
		log.Fatal("required flag \"env\" not set")
	}
	return env
}

func init() {
	Command.PersistentFlags().StringP("env", "e", "", "Target environment")

	// --root and --custom apply to "encrypt" and "decrypt" only. They stay
	// persistent because existing calls put them before the subcommand
	// ("ops secrets --root encrypt"). A major release can make them local.
	Command.PersistentFlags().BoolP(
		"root",
		"r",
		false,
		"Encrypt/Decrypt the root credential file (.helm/secret-values.yaml); encrypt and decrypt only",
	)
	Command.PersistentFlags().BoolP(
		"custom",
		"c",
		false,
		"Encrypt/Decrypt additional custom credential files",
	)

	// No command reads --custom. Keep the flag so existing calls do not fail.
	_ = Command.PersistentFlags().MarkDeprecated("custom", "it has no effect")

	listCommand := ecscmd.SecretsListCommand()
	run := listCommand.Run
	listCommand.Run = func(cmd *cobra.Command, args []string) {
		requireEnv(cmd)
		run(cmd, args)
	}

	Command.AddCommand(listCommand)
	Command.AddCommand(exportCommand)
	Command.AddCommand(encryptCommand)
	Command.AddCommand(decryptCommand)
}
