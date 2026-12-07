package azure

import (
	"ops/pkg/k8s"
	"ops/pkg/utils"
)

func AKSLogin(clusterName string, resourceGroup string) {
	utils.CheckBinary("az")

	utils.GetEnvironment("AZURE_SUBSCRIPTION_ID")

	// An explicit resource group always fetches the credentials. The check
	// of the existing contexts matches by cluster name only, so a context of
	// a cluster with the same name in another group would stay active.
	if resourceGroup != "" {
		k8s.UpdateConfigForAKS(clusterName, resourceGroup, true)
		return
	}

	if k8s.CredentialsRequired(clusterName) {
		k8s.UpdateConfigForAKS(
			clusterName,
			utils.GetEnvironment("AZURE_RESOURCE_GROUP"),
			false,
		)
	}
}
