// Package helm deploys one release of a public chart, or of a chart in the
// repository, with the helm CLI.
package helm

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"ops/pkg/config"

	"charm.land/log/v2"
)

const (
	Plan   = "plan"
	Deploy = "deploy"
	Render = "render"
)

type Options struct {
	Command string
	// Context is the kube context. Render does not use it.
	Context string
}

// args returns the arguments of helm. files are the values files in the order
// of precedence, and major is the major version of helm.
func args(cfg config.HelmConfig, o Options, files []string, major int) ([]string, error) {
	var out []string
	switch o.Command {
	case Plan:
		// The server dry run lets a chart read the objects of the cluster, for
		// example a password that it generates one time only.
		out = []string{"diff", "upgrade", cfg.Release, cfg.Chart, "--reset-values", "--allow-unreleased", "--three-way-merge", "--dry-run=server"}
	case Deploy:
		// Without --reset-values, helm uses the values of the last release when
		// the values files are empty.
		out = []string{"upgrade", cfg.Release, cfg.Chart, "--reset-values", "--install", "--create-namespace"}
		if cfg.Atomic && major >= 4 {
			out = append(out, "--rollback-on-failure")
		} else if cfg.Atomic {
			out = append(out, "--atomic")
		}
	case Render:
		out = []string{"template", cfg.Release, cfg.Chart}
	default:
		return nil, fmt.Errorf("unknown helm command %q", o.Command)
	}

	out = append(out, "--namespace", cfg.Namespace)
	if o.Command != Render {
		// Without a context, helm uses the current one, which can be another cluster.
		if o.Context == "" {
			return nil, errors.New("k8s.context is not set in the ops config; the helm backend needs it")
		}
		out = append(out, "--kube-context", o.Context)
	}
	if cfg.Repository != "" {
		out = append(out, "--repo", cfg.Repository)
	}
	if cfg.Version != "" {
		out = append(out, "--version", cfg.Version)
	}
	for _, file := range files {
		out = append(out, "--values", file)
	}
	return out, nil
}

// Run runs a command for the result of OpsConfig.HelmFor.
func Run(cfg config.HelmConfig, o Options) (err error) {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := checkFiles(append(cfg.ValuesFiles, cfg.SecretsFiles...)); err != nil {
		return err
	}
	// Check the arguments before ops decrypts a file.
	if _, err := args(cfg, o, nil, 0); err != nil {
		return err
	}
	major, err := installedMajor()
	if err != nil {
		return err
	}
	if o.Command == Plan {
		if err := checkDiffPlugin(); err != nil {
			return err
		}
	}

	// The signal must not stop ops before it removes the decrypted files.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	files, secrets, remove, err := decryptToTemp(ctx, cfg)
	defer func() { err = errors.Join(err, remove()) }()
	if err != nil {
		return err
	}
	argv, err := args(cfg, o, append(append([]string{}, cfg.ValuesFiles...), files...), major)
	if err != nil {
		return err
	}
	return execHelm(ctx, argv, secrets, o.Command)
}

func execHelm(ctx context.Context, argv, secrets []string, command string) error {
	log.Info("Helm command", "cmd", append([]string{"helm"}, argv...))
	cmd := exec.CommandContext(ctx, "helm", argv...)
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	if command != Deploy {
		// A plugin can hold the output open after helm stops. A deployment has
		// no limit, because the limit would also stop its rollback.
		cmd.WaitDelay = 5 * time.Second
	}
	cmd.Stdin = os.Stdin
	// An error of a template can have the value that it could not parse.
	stderr := &redactWriter{w: os.Stderr, secrets: secrets}
	cmd.Stderr = stderr

	var manifests bytes.Buffer
	stdout := &redactWriter{w: os.Stdout, secrets: secrets}
	switch command {
	case Render:
		cmd.Stdout = &manifests
	case Deploy:
		// The notes of a chart can have a value.
		cmd.Stdout = stdout
	default:
		cmd.Stdout = os.Stdout
	}
	err := errors.Join(cmd.Run(), stdout.Flush(), stderr.Flush())
	if err != nil {
		return fmt.Errorf("helm %s: %w", argv[0], err)
	}
	if command != Render {
		return nil
	}
	hidden, err := hideSecretData(manifests.Bytes())
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(hidden)
	return err
}

func checkFiles(files []string) error {
	for _, file := range files {
		if _, err := os.Stat(file); err != nil {
			return fmt.Errorf("helm values file: %w", err)
		}
	}
	return nil
}

// output does not print stdout, which can have secret values.
func output(ctx context.Context, name string, argv ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, argv...)
	cmd.WaitDelay = 5 * time.Second
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s %s: %w\n%s", name, argv[0], err, stderr.String())
	}
	return stdout.Bytes(), nil
}
