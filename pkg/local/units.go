package local

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	pkgapp "ops/pkg/app"
	"ops/pkg/config"
	pkgecs "ops/pkg/ecs"
)

// DiscoveredUnit is a unit with the data that the secret provider needs.
type DiscoveredUnit struct {
	Unit
	// AppConfig is the full app config of the unit.
	AppConfig pkgapp.AppConfig
	// SecretsName is the name of the secret of the unit, without the
	// environment.
	SecretsName string
}

// Discover returns the units of the repository that declare the section env
// in their deploy config, sorted by ID. A unit without that section is not
// part of the local environment. In mono-repo mode it reads
// <apps dir>/*/deploy/config.toml; in single-repo mode it reads
// deploy/config.toml.
func Discover(cfg *config.OpsConfig, env string) ([]DiscoveredUnit, error) {
	paths := []string{}
	if cfg.IsMonoRepo() {
		for _, root := range cfg.AppsDirPaths() {
			matches, err := filepath.Glob(filepath.Join(root, "*", "deploy", "config.toml"))
			if err != nil {
				return nil, fmt.Errorf("searching the app configs under %s: %w", root, err)
			}
			paths = append(paths, matches...)
		}
	} else {
		path, err := cfg.ResolveAppConfigPath("", "")
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)

	units := []DiscoveredUnit{}
	for _, path := range paths {
		appCfg, err := pkgapp.LoadAppConfig(path)
		if err != nil {
			return nil, err
		}
		section, ok := appCfg[env]
		if !ok {
			continue
		}
		merged, err := pkgecs.ResolveConfig(pkgecs.BaseConfigFor(cfg, env), appCfg, env)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

		root := filepath.Dir(filepath.Dir(path))
		dockerfile := filepath.Join(root, "Dockerfile")
		if info, err := os.Stat(dockerfile); err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s: the unit has no Dockerfile at %s", path, dockerfile)
		}

		refs, err := pkgapp.NormalizeSecretRefs(section.Secrets)
		if err != nil {
			return nil, fmt.Errorf("%s: %s.secrets: %w", path, env, err)
		}
		secrets := make([]string, 0, len(refs))
		for name := range refs {
			secrets = append(secrets, name)
		}
		sort.Strings(secrets)

		units = append(units, DiscoveredUnit{
			Unit: Unit{
				ID:      merged.Name,
				Root:    root,
				Section: merged.AppSection,
				Secrets: secrets,
				Dev:     section.Dev,
				// The same values as "ops build" for this environment.
				BuildArgs: pkgapp.ResolveBuildArgs(appCfg, env),
			},
			AppConfig:   appCfg,
			SecretsName: merged.SecretsName,
		})
	}

	sort.Slice(units, func(i, j int) bool { return units[i].ID < units[j].ID })
	return units, nil
}
