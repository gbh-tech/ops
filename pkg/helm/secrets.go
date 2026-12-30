package helm

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"ops/pkg/config"
	"ops/pkg/werf"

	"charm.land/log/v2"
	"gopkg.in/yaml.v3"
)

// ConvertSecrets encrypts or decrypts each file of secrets_files in place.
func ConvertSecrets(cfg config.HelmConfig, command string) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if len(cfg.SecretsFiles) == 0 {
		return errors.New("helm.secrets_files is empty")
	}
	if err := checkFiles(cfg.SecretsFiles); err != nil {
		return err
	}
	for _, file := range cfg.SecretsFiles {
		if cfg.SecretsFormat == config.HelmSecretsWerf {
			werf.CommandWithSecrets(config.WerfConfig{}, &werf.CommandSecretsOptions{Command: command, FilePath: file})
			continue
		}
		cmd := exec.Command("sops", command, "--in-place", file)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sops %s %s: %w", command, file, err)
		}
		log.Info("Secret file changed", "command", command, "file", file)
	}
	return nil
}

// decryptToTemp writes the decrypted files to a private directory outside the
// repository. secrets has the values, to hide them in the output of helm. The
// caller must call remove, also after an error.
func decryptToTemp(ctx context.Context, cfg config.HelmConfig) (files, secrets []string, remove func() error, err error) {
	remove = func() error { return nil }
	if len(cfg.SecretsFiles) == 0 {
		return nil, nil, remove, nil
	}
	dir, err := os.MkdirTemp("", "ops-helm-")
	if err != nil {
		return nil, nil, remove, err
	}
	remove = func() error { return os.RemoveAll(dir) }

	for i, file := range cfg.SecretsFiles {
		if err := ctx.Err(); err != nil {
			return nil, nil, remove, err
		}
		values, err := decrypt(ctx, cfg.SecretsFormat, file)
		if err != nil {
			return nil, nil, remove, err
		}
		found, err := secretStrings(values)
		if err != nil {
			return nil, nil, remove, fmt.Errorf("%s: %w", file, err)
		}
		secrets = append(secrets, found...)
		path := filepath.Join(dir, fmt.Sprintf("%d-%s", i, filepath.Base(file)))
		if err := os.WriteFile(path, values, 0o600); err != nil {
			return nil, nil, remove, err
		}
		files = append(files, path)
	}
	return files, secrets, remove, nil
}

func decrypt(ctx context.Context, format, file string) ([]byte, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if err := checkFormat(format, file, content); err != nil {
		return nil, err
	}
	if format == config.HelmSecretsSOPS {
		return output(ctx, "sops", "decrypt", file)
	}
	return werf.DecryptValues(ctx, file)
}

// checkFormat stops before a tool reads a file of the other format.
func checkFormat(format, file string, content []byte) error {
	var metadata struct {
		SOPS map[string]any `yaml:"sops"`
	}
	// A type error leaves the map empty: the file is not a SOPS file.
	_ = yaml.Unmarshal(content, &metadata)
	_, isSOPS := metadata.SOPS["mac"]

	switch {
	case format == config.HelmSecretsSOPS && !isSOPS:
		return fmt.Errorf("%s is not encrypted with SOPS; run \"ops secrets encrypt\"", file)
	case format == config.HelmSecretsWerf && isSOPS:
		return fmt.Errorf("%s is encrypted with SOPS; set helm.secrets_format to %q", file, config.HelmSecretsSOPS)
	}
	return nil
}
