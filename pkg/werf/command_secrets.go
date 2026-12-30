package werf

import (
	"context"
	"ops/pkg/config"
	"ops/pkg/utils"

	"charm.land/log/v2"
)

type CommandSecretsOptions struct {
	Command  string
	FilePath string
}

// CommandWithSecrets runs `werf helm secret values {encrypt|decrypt}` on a
// single file, overwriting it in place.
func CommandWithSecrets(cfg config.WerfConfig, options *CommandSecretsOptions) {
	utils.RequiredFileExists(DefaultSecretKey)
	if err := checkVersion(cfg, false); err != nil {
		log.Fatal("Wrong werf version", "err", err)
	}
	if options.Command == "encrypt" && cfg.Version == 0 {
		if major, err := installedMajor(); err == nil && major >= 3 {
			log.Warn("werf v2 cannot read a file that werf v3 encrypts. Set werf.version in the ops config to stop the other version.")
		}
	}

	err := execWerf([]string{
		"helm",
		"secret",
		"values",
		options.Command,
		options.FilePath,
		"-o",
		options.FilePath,
	})
	if err != nil {
		log.Fatal("Failed to execute Werf command", "err", err)
	}

	if options.Command == "decrypt" {
		log.Info("Secret file(s) successfully decrypted!", "file", options.FilePath)
	}

	if options.Command == "encrypt" {
		log.Info("Secret file(s) successfully encrypted!", "file", options.FilePath)
	}
}

// DecryptValues returns the decrypted content of a file and does not change it.
func DecryptValues(ctx context.Context, file string) ([]byte, error) {
	return output(ctx, "helm", "secret", "values", "decrypt", file)
}
