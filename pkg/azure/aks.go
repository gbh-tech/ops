package azure

import (
	"cmp"
	"os"

	"ops/pkg/config"
	"ops/pkg/k8s"
	"ops/pkg/utils"

	"charm.land/log/v2"
)

// AKSLogin fetches the credentials of a cluster into the kube config. It
// always fetches them: a context with a similar name can be another cluster.
// The environment variables come before the config, as in earlier versions.
func AKSLogin(cfg config.AzureConfig, clusterName, resourceGroup, context string) {
	utils.CheckBinary("az")
	k8s.UpdateConfigForAKS(k8s.AKSCluster{
		Name:          clusterName,
		ResourceGroup: cmp.Or(resourceGroup, os.Getenv("AZURE_RESOURCE_GROUP"), cfg.ResourceGroup),
		Subscription:  Subscription(cfg),
		Context:       context,
	})
}

// Subscription returns the subscription of the project. It stops the command
// when none is set, because az would use its active one.
func Subscription(cfg config.AzureConfig) string {
	id := cmp.Or(os.Getenv("AZURE_SUBSCRIPTION_ID"), cfg.SubscriptionID)
	if id == "" {
		log.Fatal("Set azure.subscription_id in the ops config, or AZURE_SUBSCRIPTION_ID")
	}
	return id
}
