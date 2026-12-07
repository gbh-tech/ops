package secrets

import (
	"ops/pkg/config"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

type secretsCommandOptions struct {
	Env  string
	Root bool
}

var Command = &cobra.Command{
	Use:   "secrets",
	Short: "Manage deployment/applications secrets stored in version control by the deployment provider (Werf, Ansible Vault, etc)",
}

// requireWerfProvider fatals with a clear message when the deployment provider
// is not werf, since the secrets commands invoke the werf CLI directly.
func requireWerfProvider() {
	cfg := config.LoadConfig()
	if cfg.DeploymentProvider() != "werf" {
		log.Fatal(
			"ops secrets requires the active deployment provider to be \"werf\"",
			"current", cfg.DeploymentProvider(),
		)
	}
}

func secretsCommandFlags(cmd *cobra.Command) secretsCommandOptions {
	envi, _ := cmd.Flags().GetString("env")
	root, _ := cmd.Flags().GetBool("root")

	return secretsCommandOptions{
		Env:  envi,
		Root: root,
	}
}

func init() {
	Command.PersistentFlags().StringP("env", "e", "", "Target environment")
	Command.PersistentFlags().BoolP(
		"root",
		"r",
		false,
		"Encrypt/Decrypt the root credential file (.helm/secret-values.yaml)",
	)
	Command.PersistentFlags().BoolP(
		"custom",
		"c",
		false,
		"Encrypt/Decrypt additional custom credential files",
	)

	// No command reads --custom. Keep the flag so existing calls do not fail.
	_ = Command.PersistentFlags().MarkDeprecated("custom", "it has no effect")

	Command.AddCommand(encryptCommand)
	Command.AddCommand(decryptCommand)
}
