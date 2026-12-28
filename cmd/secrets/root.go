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

	// --root applies to "encrypt" and "decrypt" only, so each of the two
	// declares it.
	for _, c := range []*cobra.Command{encryptCommand, decryptCommand} {
		c.Flags().BoolP(
			"root",
			"r",
			false,
			"Encrypt/Decrypt the root credential file (.helm/secret-values.yaml)",
		)
	}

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
