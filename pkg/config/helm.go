package config

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Formats of the files of helm.secrets_files.
const (
	HelmSecretsWerf = "werf"
	HelmSecretsSOPS = "sops"
)

// HelmConfig describes one release of a public chart, or of a chart in the
// repository. It accepts {env} in Release, Namespace and the files.
type HelmConfig struct {
	// Repository is the http(s) URL of a chart repository. It is empty for an
	// OCI chart and for a chart in the repository.
	Repository string `mapstructure:"repository"`
	// Chart is a name in Repository, an oci:// reference, or a path that
	// starts with "." or "/".
	Chart string `mapstructure:"chart"`
	// Version is the exact version of a remote chart.
	Version string `mapstructure:"version"`
	// Release defaults to the project.
	Release   string `mapstructure:"release"`
	Namespace string `mapstructure:"namespace"`

	ValuesFiles  []string `mapstructure:"values_files"`
	SecretsFiles []string `mapstructure:"secrets_files"`
	// SecretsFormat is "werf" (default) or "sops".
	SecretsFormat string `mapstructure:"secrets_format"`

	Atomic bool `mapstructure:"atomic"`
}

const ociScheme = "oci://"

var exactVersionRe = regexp.MustCompile(`^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// HelmFor returns the helm section with the defaults and the values of env.
func (c *OpsConfig) HelmFor(env string) HelmConfig {
	expand := func(s string) string { return strings.ReplaceAll(s, "{env}", env) }
	expandAll := func(in []string) []string {
		out := make([]string, 0, len(in))
		for _, s := range in {
			out = append(out, expand(s))
		}
		return out
	}

	h := c.Helm
	h.Release = expand(cmp.Or(h.Release, c.Project))
	h.Namespace = expand(h.Namespace)
	h.ValuesFiles = expandAll(h.ValuesFiles)
	h.SecretsFiles = expandAll(h.SecretsFiles)
	h.SecretsFormat = cmp.Or(h.SecretsFormat, HelmSecretsWerf)
	return h
}

// Validate checks the result of HelmFor.
func (h HelmConfig) Validate() error {
	switch {
	case h.Chart == "":
		return errors.New("helm.chart is not set")
	case h.Release == "":
		return errors.New("helm.release is not set, and the config has no project")
	case h.Namespace == "":
		return errors.New("helm.namespace is not set")
	}
	if err := h.validateSource(); err != nil {
		return err
	}
	return h.validateSecretsFormat()
}

func (h HelmConfig) validateSource() error {
	local := strings.HasPrefix(h.Chart, ".") || filepath.IsAbs(h.Chart)
	oci := strings.HasPrefix(h.Chart, ociScheme)

	switch {
	case h.Repository != "" && (local || oci):
		return fmt.Errorf("helm.repository is for the name of a chart; remove it for the chart %q", h.Chart)
	case h.Repository != "" && !strings.HasPrefix(h.Repository, "https://") && !strings.HasPrefix(h.Repository, "http://"):
		return errors.New("helm.repository must be an http(s) URL; for an OCI registry, set helm.chart to oci://<host>/<path>/<name>")
	case h.Repository == "" && !local && !oci:
		return fmt.Errorf("helm.chart %q needs helm.repository; write the path of a chart in the repository as ./%s", h.Chart, h.Chart)
	case local && h.Version != "":
		return errors.New("helm.version is for a remote chart; Chart.yaml has the version of a chart in the repository")
	case !local && !exactVersionRe.MatchString(h.Version):
		return fmt.Errorf("helm.version must be an exact version, for example 8.10.1, and not %q", h.Version)
	}
	return nil
}

func (h HelmConfig) validateSecretsFormat() error {
	switch h.SecretsFormat {
	case HelmSecretsWerf, HelmSecretsSOPS:
		return nil
	}
	return fmt.Errorf("helm.secrets_format %q is not supported (use %q or %q)", h.SecretsFormat, HelmSecretsWerf, HelmSecretsSOPS)
}
