package registry

import (
	"ops/pkg/aws"
	"ops/pkg/azure"
	"ops/pkg/config"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

type loginCommandOptions struct {
	URL string
	Env string
}

var LoginCommand = &cobra.Command{
	Use:   "registry-login",
	Short: "Logs in to the specified container image registry",
	Run: func(cmd *cobra.Command, args []string) {
		config := config.LoadConfig()
		opts := loginCommandFlags(cmd)
		if opts.Env != "" {
			scoped, err := config.ForEnv(opts.Env)
			if err != nil {
				log.Fatal("No AWS account for this environment. Add it to aws.accounts in the ops config.", "env", opts.Env, "err", err)
			}
			config = scoped
		}

		registryType := config.RegistryType()
		registryURL := config.RegistryURL()

		log.Info(
			"Detected container registry type:",
			"type",
			registryType,
		)
		log.Info(
			"Detected container registry:",
			"url",
			registryURL,
		)

		switch registryType {
		case "ecr":
			url := opts.URL
			if url == "" {
				url = registryURL
			}

			if url == "" {
				log.Fatal("Container registry URL was not provided. Check your Ops config, or use the --url or --env flag.")
			}

			aws.ECRLogin(url, config.AWS.Region)
		case "acr":
			url := opts.URL
			if url == "" {
				url = registryURL
			}
			azure.ACRLogin(url, azure.Subscription(config.Azure))
		case "gar":
			log.Fatal("Google Artifact Registry is not supported by Ops.")
		default:
			log.Fatal("No registry kind could be derived for the active cloud provider.", "cloud", config.CloudProvider())
		}
	},
}

func loginCommandFlags(cmd *cobra.Command) loginCommandOptions {
	url, _ := cmd.Flags().GetString("url")
	env, _ := cmd.Flags().GetString("env")

	return loginCommandOptions{
		URL: url,
		Env: env,
	}
}

func init() {
	LoginCommand.Flags().StringP(
		"url",
		"u",
		"",
		"Container registry URL",
	)
	LoginCommand.Flags().StringP(
		"env",
		"e",
		"",
		"Log in to the registry of this environment (with aws.accounts and no registry.account_id)",
	)
}
