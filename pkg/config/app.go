package config

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"ops/pkg/app"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

const globalSection = "global"

// AppSelection names the app of a command.
type AppSelection struct {
	Name string
	// File replaces deploy/config.toml, as --app-config does.
	File string
	Env  string
	// KeepDeployment ignores the deployment of the app, for --deployment.
	KeepDeployment bool
}

// ForApp returns the config of one app: the general config with the deployment
// and the helm and werf tables of the app config file. It also returns the
// directory of the app. The error is fs.ErrNotExist when the app has no file.
func (c *OpsConfig) ForApp(sel AppSelection) (*OpsConfig, string, error) {
	path, err := c.ResolveAppConfigPath(sel.Name, sel.File)
	if err != nil {
		return nil, "", fmt.Errorf("resolving the config of the app %q: %w", sel.Name, err)
	}
	file, err := app.LoadAppConfig(path)
	if err != nil {
		return nil, "", fmt.Errorf("loading the config of the app %q: %w", sel.Name, err)
	}

	scoped, err := c.withApp(sel, file)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", path, err)
	}
	return scoped, c.resolveAppRoot(sel.Name), nil
}

func (c *OpsConfig) withApp(sel AppSelection, file app.AppConfig) (*OpsConfig, error) {
	for name, section := range file {
		if name != globalSection && section.Deployment != "" {
			return nil, fmt.Errorf("[%s] cannot set deployment; set it in [global]", name)
		}
	}

	scoped := *c
	scoped.Project = cmp.Or(file[globalSection].Name, sel.Name)
	if deployment := file[globalSection].Deployment; deployment != "" && !sel.KeepDeployment {
		if !slices.Contains(supportedDeployments, deployment) {
			return nil, fmt.Errorf("deployment %q is not supported (use one of %q)", deployment, supportedDeployments)
		}
		scoped.Deployment = deployment
	}

	// The release of the general config would be the same for all the apps.
	scoped.Helm.Release = ""
	// The commands run in the directory of the app, and this path is relative to
	// the general config.
	if strings.HasPrefix(c.Helm.Chart, ".") {
		chart, err := filepath.Abs(c.Helm.Chart)
		if err != nil {
			return nil, err
		}
		scoped.Helm.Chart = chart
	}

	sections := []string{globalSection}
	if sel.Env != "" && sel.Env != globalSection {
		sections = append(sections, sel.Env)
	}
	for _, name := range sections {
		if err := scoped.overlay(name, "helm", file[name].Helm, &scoped.Helm); err != nil {
			return nil, err
		}
		if err := scoped.overlay(name, "werf", file[name].Werf, &scoped.Werf); err != nil {
			return nil, err
		}
	}

	if scoped.Deployment == "helm" && c.Helm.Release != "" && scoped.Helm.Release == "" {
		return nil, errors.New("helm.release of the ops config gives each app the same release; remove it, or set release in [global.helm]")
	}
	return &scoped, nil
}

// overlay writes the keys of a table of the app over the general values in out.
func (c *OpsConfig) overlay(section, backend string, table map[string]any, out any) error {
	if len(table) == 0 {
		return nil
	}
	if c.Deployment != backend {
		return fmt.Errorf("[%s.%s] has no effect: the app uses the %s backend", section, backend, c.Deployment)
	}
	// ZeroFields makes a list of the app replace the general one. Without it,
	// the decoder writes in the list that all the apps share.
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{Result: out, ErrorUnused: true, ZeroFields: true})
	if err != nil {
		return err
	}
	if err := dec.Decode(table); err != nil {
		return fmt.Errorf("[%s.%s]: %w", section, backend, err)
	}
	return nil
}

// AppNames returns the names of the directories that have an app config file.
func (c *OpsConfig) AppNames() []string {
	var names []string
	for _, root := range c.AppsDirPaths() {
		// Glob returns an error only for a bad pattern.
		paths, _ := filepath.Glob(filepath.Join(root, "*", "deploy", "config.toml"))
		for _, path := range paths {
			names = append(names, filepath.Base(filepath.Dir(filepath.Dir(path))))
		}
	}
	slices.Sort(names)
	return names
}

// SelectDeployment makes the next calls of LoadConfig use this deployment
// provider, as --deployment does.
func SelectDeployment(name string) {
	viper.Set("deployment", name)
}
