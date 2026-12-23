package werf

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"ops/pkg/config"

	"charm.land/log/v2"
	"gopkg.in/yaml.v3"
)

// writeEnvFiles renders the chart of env and writes each file of
// werf.env_files. It replaces an existing file, so no value of another
// environment stays in it.
func writeEnvFiles(cfg config.WerfConfig, env string) error {
	args, err := Args(cfg, Options{Command: "render", Env: env})
	if err != nil {
		return err
	}
	log.Info("Rendering the chart for werf.env_files", "env", env)
	manifests, err := output(args...)
	if err != nil {
		return err
	}
	for _, file := range cfg.EnvFiles {
		if file.Path == "" || file.ConfigMap == "" {
			return errors.New("each entry of werf.env_files needs path and configmap")
		}
		data, err := configMapData(manifests, file.ConfigMap)
		if err != nil {
			return err
		}
		content, err := dotenv(data)
		if err != nil {
			return fmt.Errorf("ConfigMap %s: %w", file.ConfigMap, err)
		}
		if err := os.WriteFile(file.Path, content, 0o644); err != nil {
			return err
		}
		log.Info("Wrote the env file", "path", file.Path, "configmap", file.ConfigMap, "env", env)
	}
	return nil
}

func configMapData(manifests []byte, name string) (map[string]string, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(manifests))
	for {
		var doc struct {
			Kind     string
			Metadata struct{ Name string }
			Data     yaml.Node
		}
		err := decoder.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("the chart has no ConfigMap %q", name)
		}
		if err != nil {
			return nil, fmt.Errorf("reading the rendered chart: %w", err)
		}
		if doc.Kind == "ConfigMap" && doc.Metadata.Name == name {
			data := map[string]string{}
			return data, doc.Data.Decode(&data)
		}
	}
}

func dotenv(data map[string]string) ([]byte, error) {
	var out bytes.Buffer
	for _, key := range slices.Sorted(maps.Keys(data)) {
		if strings.ContainsAny(data[key], "'\n") {
			return nil, fmt.Errorf("the value of %s has a quote or a line break, which a dotenv file cannot hold", key)
		}
		fmt.Fprintf(&out, "%s='%s'\n", key, data[key])
	}
	return out.Bytes(), nil
}
