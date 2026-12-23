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

// valuesArgs returns the --values and --secret-values arguments of an
// environment.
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

// resolveFiles replaces {env} in files and paths, and lists the files of each
// path. A missing file, or a missing path that has {env}, is an error: the
// environment does not exist.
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

// checkOneEnv returns an error when a directory has files of an environment
// other than env. werf merges all the files that it gets, so such a file
// changes the release of env. A file belongs to an environment when
// .helm/secrets has a file with its name. A directory that has <env>.yaml has
// one file for each environment, so any other file there is also an error.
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

// SecretFile returns the secret values file of an environment.
func SecretFile(env string) string {
	return filepath.Join(secretsDir, env+".yaml")
}
