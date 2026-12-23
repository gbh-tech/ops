package k8s

import (
	"errors"
	"os"
	"os/exec"
	"strings"

	"charm.land/log/v2"
)

// AKSCluster identifies an AKS cluster. Context is the name of the kube
// config context to write; az uses the cluster name when it is empty.
type AKSCluster struct {
	Name, ResourceGroup, Subscription, Context string
}

func aksCredentialsCommand(c AKSCluster) []string {
	cmd := []string{
		"az", "aks", "get-credentials",
		"--resource-group", c.ResourceGroup,
		"--name", c.Name,
		"--subscription", c.Subscription,
		"--overwrite-existing",
	}
	if c.Context != "" {
		cmd = append(cmd, "--context", c.Context)
	}
	return cmd
}

func CredentialsRequired(clusterName string) bool {
	clusters := GetContexts()

	for _, context := range clusters {
		// We split the string by "/" to get the cluster name in case the
		// context uses a different format.
		parts := strings.Split(context, "/")
		if strings.Contains(parts[len(parts)-1], clusterName) {
			log.Warn(
				"An entry in the kube-config was found. Skipping authentication!",
				"clusterName",
				clusterName,
			)
			log.Info("Set current context to selected cluster...")
			SetConfig(clusterName)

			return false
		}
	}

	return true
}

// UpdateConfigForAKS fetches the credentials of an AKS cluster into the kube
// config, replaces the entry with the same name and selects it.
func UpdateConfigForAKS(c AKSCluster) {
	cmd := aksCredentialsCommand(c)

	log.Info(
		"Executing command:",
		"command",
		strings.Join(cmd, " "),
	)

	aksCredentials := exec.Command(cmd[0], cmd[1:]...)
	aksCredentials.Stderr = os.Stderr
	if err := aksCredentials.Run(); err != nil {
		var execError *exec.Error
		if errors.As(err, &execError) {
			log.Fatal("Command execution failed", "name", execError.Name, "err", execError.Err)
		}
		log.Fatal("Failed to get Azure Kubernetes Service credentials", "err", err)
	}

	log.Info("Azure Kubernetes Service credentials added")
}
