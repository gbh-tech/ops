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

// resolveFiles stops on a missing {env} path, because the environment does not
// exist, and on files that can belong to another environment, because werf
// would merge them into the release.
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
		err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && root == path {
				return fmt.Errorf("%s is a directory without {env}: ops cannot know the environment of its files; "+
					"use {env} in the path, or list the files in werf.values_files or werf.secrets_files", path)
			}
			if name := stem(file); file != root && name != "" && name != env {
				for _, known := range []string{strings.ReplaceAll(path, "{env}", name), SecretFile(name)} {
					if _, err := os.Stat(known); err == nil {
						return fmt.Errorf("%s: %s belongs to the environment %q, and not to %q", path, file, name, env)
					}
				}
			}
			if !entry.IsDir() {
				out = append(out, file)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func stem(file string) string {
	return strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
}

func SecretFile(env string) string {
	return filepath.Join(secretsDir, env+".yaml")
}
