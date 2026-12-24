package aws

import (
	"charm.land/log/v2"
	"ops/pkg/k8s"
	"os/exec"
	"strings"
)

// EKSLogin always fetches the credentials when context is set, to create the
// context with that name.
func EKSLogin(clusterName, awsRegion, context string) {
	if context != "" || k8s.CredentialsRequired(clusterName) {
		updateConfigForEKS(awsRegion, clusterName, context)
	}
}

func eksArgs(awsRegion, clusterName, context string) []string {
	args := []string{"eks", "update-kubeconfig", "--region", awsRegion, "--name", clusterName}
	if context != "" {
		args = append(args, "--alias", context)
	}
	return args
}

func updateConfigForEKS(awsRegion, clusterName, context string) {
	cmd := exec.Command("aws", eksArgs(awsRegion, clusterName, context)...)

	log.Info(
		"Executing command:",
		"command",
		strings.Join(cmd.Args, " "),
	)

	if output, err := cmd.CombinedOutput(); err != nil {
		log.Fatal("Failed to get AWS EKS credentials", "err", err, "output", string(output))
	}

	log.Info("AWS EKS credentials added")
}
