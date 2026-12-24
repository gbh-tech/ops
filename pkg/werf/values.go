package werf

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"ops/pkg/config"

	"charm.land/log/v2"
)

func valuesArgs(cfg config.WerfConfig, env string) ([]string, error) {
	args := []string{}
	for _, group := range []struct {
		flag         string
		files, paths []string
	}{
		{"--values", cfg.ValuesFiles, cfg.ValuesPaths},
		{"--secret-values", cfg.SecretsFiles, cfg.SecretsPaths},
	} {
		files, err := resolveFiles(group.files, group.paths, env)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			args = append(args, group.flag, file)
		}
	}
	return args, nil
}

// resolveFiles stops on a missing {env} path: the environment does not exist.
func resolveFiles(files, paths []string, env string) ([]string, error) {
	out := []string{}
	for _, file := range files {
		file = strings.ReplaceAll(file, "{env}", env)
		if _, err := os.Stat(file); err != nil {
			return nil, fmt.Errorf("werf values file: %w", err)
		}
		out = append(out, file)
	}
	for _, path := range paths {
		root := strings.ReplaceAll(path, "{env}", env)
		if _, err := os.Stat(root); err != nil {
			if root != path {
				return nil, fmt.Errorf("werf values path: %w", err)
			}
			log.Info("Could not find values files here!", "path", root)
			continue
		}
		found := []string{}
		err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				found = append(found, file)
			}
			return err
		})
		if err != nil {
			return nil, err
		}
		if root == path {
			if err := checkOneEnv(path, found, env); err != nil {
				return nil, err
			}
		}
		out = append(out, found...)
	}
	return out, nil
}

// checkOneEnv stops on a directory with files of another environment, because
// werf would merge them into the release of env.
// shortcut: it knows an environment by its file in .helm/secrets or by
// <env>.yaml in the directory; list the environments in the config if a
// repository needs more.
func checkOneEnv(dir string, files []string, env string) error {
	perEnv := false
	for _, file := range files {
		perEnv = perEnv || stem(file) == env
	}
	for _, file := range files {
		if stem(file) != env && (perEnv || isEnv(stem(file))) {
			return fmt.Errorf(
				"%s has files for more than one environment (%s); write %s/{env}.yaml in the ops config",
				dir, file, strings.TrimSuffix(dir, "/"),
			)
		}
	}
	return nil
}

func isEnv(name string) bool {
	_, err := os.Stat(SecretFile(name))
	return err == nil
}

func stem(file string) string {
	return strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
}

func SecretFile(env string) string {
	return filepath.Join(secretsDir, env+".yaml")
}
