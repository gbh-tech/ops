package kube

import (
	"ops/pkg/aws"
	"ops/pkg/azure"
	"ops/pkg/config"
	"ops/pkg/k8s"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

type kubeConfigCommandOptions struct {
	ClusterName   string
	CloudProvider string
	ResourceGroup string
	Env           string
}

var ConfigCommand = &cobra.Command{
	Use:   "kube-config",
	Short: "Updates local kube config file by authenticating cloud-managed k8s clusters",
	Run: func(cmd *cobra.Command, args []string) {
		config := config.LoadConfig()
		opts := kubeConfigCommandFlags(cmd)
		if opts.Env == "" {
			opts.Env = config.Env
		}

		if opts.ClusterName == "" {
			opts.ClusterName = config.K8s.ClusterFor(opts.Env)
		}

		switch config.CloudProvider() {
		case "aws":
			aws.EKSLogin(opts.ClusterName, config.AWS.Region, config.K8s.ContextFor(opts.Env))
		case "azure":
			azure.AKSLogin(config.Azure, opts.ClusterName, opts.ResourceGroup, config.K8s.ContextFor(opts.Env))
		default:
			log.Fatal(
				"Current cloud provider is not yet supported by Op.",
				"cloudProvider",
				config.CloudProvider(),
			)
		}

		log.Info(
			"Current active cluster",
			"clusterName",
			k8s.GetCurrentContext(),
		)
	},
}

func kubeConfigCommandFlags(cmd *cobra.Command) kubeConfigCommandOptions {
	name, _ := cmd.Flags().GetString("cluster-name")
	resourceGroup, _ := cmd.Flags().GetString("resource-group")
	env, _ := cmd.Flags().GetString("env")

	return kubeConfigCommandOptions{
		ClusterName:   name,
		ResourceGroup: resourceGroup,
		Env:           env,
	}
}

func init() {
	ConfigCommand.Flags().StringP(
		"cluster-name",
		"c",
		"",
		"Cluster name used to authenticate",
	)

	ConfigCommand.Flags().StringP(
		"resource-group",
		"r",
		"",
		"Azure resource group of the cluster (defaults to AZURE_RESOURCE_GROUP, then azure.resource_group)",
	)
	ConfigCommand.Flags().StringP("env", "e", "", "Environment of the cluster (defaults to env in config)")
}
