package werf

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"

	"ops/pkg/config"

	"charm.land/log/v2"
)

// Options are the inputs of one werf command.
type Options struct {
	Command string
	Env     string
	Repo    string
	// Context is the kube config context. When empty, werf uses the current one.
	Context string
	// Services are the images to build and roll out. When empty, werf uses all.
	Services []string
	// Tag is an additional tag: <image>-<Tag>. For "export" it is the full
	// destination that werf needs.
	Tag string
}

// Args returns the argument list of a werf command, without "werf". Each
// command gets only the flags that it accepts in werf v2 and v3.
func Args(cfg config.WerfConfig, o Options) ([]string, error) {
	if !slices.Contains(Commands, o.Command) {
		return nil, fmt.Errorf("unknown werf command %q; supported: %v", o.Command, Commands)
	}
	is := func(commands ...string) bool { return slices.Contains(commands, o.Command) }

	args := []string{o.Command}
	if len(o.Services) > 0 {
		if !is("build", "converge", "plan") {
			return nil, fmt.Errorf("werf %s does not accept a service", o.Command)
		}
		args = append(args, o.Services...)
	}
	args = append(args, "--env", o.Env, "--dev")

	if is("build", "converge", "export", "plan") {
		if o.Repo == "" {
			return nil, errors.New("no image repository; set registry.url in the ops config or use --repo")
		}
		args = append(args, "--repo", o.Repo)
	}
	if o.Tag != "" {
		switch {
		case is("build", "converge", "plan"):
			args = append(args, "--add-custom-tag", "%image%-"+o.Tag)
		case is("export"):
			args = append(args, "--tag", o.Tag)
		default:
			return nil, fmt.Errorf("werf %s does not accept a tag", o.Command)
		}
	}
	if o.Context != "" && is("converge", "dismiss", "plan") {
		args = append(args, "--kube-context", o.Context)
	}
	if cfg.Atomic && is("converge") {
		args = append(args, "--atomic")
	}
	if is("converge", "plan", "render") {
		values, err := valuesArgs(cfg, o.Env)
		if err != nil {
			return nil, err
		}
		args = append(args, values...)
	}
	return args, nil
}

// Run runs a werf command with the terminal of the caller.
func Run(cfg config.WerfConfig, o Options) error {
	args, err := Args(cfg, o)
	if err != nil {
		return err
	}
	if err := checkVersion(cfg, len(o.Services) > 0 && o.Command != "build"); err != nil {
		return err
	}
	if len(cfg.EnvFiles) > 0 && slices.Contains([]string{"build", "converge", "export", "plan"}, o.Command) {
		if err := writeEnvFiles(cfg, o.Env); err != nil {
			return err
		}
	}
	return execWerf(args)
}

func execWerf(args []string) error {
	log.Info("Werf command", "cmd", append([]string{"werf"}, args...))
	cmd := exec.Command("werf", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("werf %s: %w", args[0], err)
	}
	return nil
}

// output runs a werf command and returns its stdout. It does not print
// stdout, which can have secret values.
func output(args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("werf", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("werf %s: %w\n%s", args[0], err, stderr.String())
	}
	return stdout.Bytes(), nil
}
