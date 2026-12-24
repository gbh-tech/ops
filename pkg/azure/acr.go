package azure

import (
	"errors"
	"os"
	"os/exec"
	"strings"

	"ops/pkg/utils"

	"charm.land/log/v2"
)

func ACRLogin(url, subscription string) {
	utils.CheckBinary("az")
	args, err := acrLoginArgs(url, subscription)
	if err != nil {
		log.Fatal("Cannot log in to the registry", "url", url, "err", err)
	}
	cmd := exec.Command("az", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal("Failed to log in to Azure Container Registry", "url", url, "err", err)
	}
	log.Info("Logged in to Azure Container Registry", "url", url)
}

func acrLoginArgs(url, subscription string) ([]string, error) {
	host, _, _ := strings.Cut(strings.TrimPrefix(url, "https://"), "/")
	if !strings.HasSuffix(host, ".azurecr.io") || strings.HasPrefix(host, ".") {
		return nil, errors.New("the registry URL must be <name>.azurecr.io; check registry.url in the ops config")
	}
	// az removes the suffix, and the domain name label that some hosts have.
	args := []string{"acr", "login", "--name", host}
	if subscription != "" {
		args = append(args, "--subscription", subscription)
	}
	return args, nil
}
