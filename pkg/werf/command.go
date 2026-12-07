package werf

import (
	"ops/pkg/config"
	"slices"

	"charm.land/log/v2"
)

// commandsWithoutValues lists the werf commands that do not accept --values
// and --secret-values. "werf dismiss" removes a release and renders nothing.
var commandsWithoutValues = []string{"dismiss"}

// appendValuesAndSecrets appends configured werf values and secret values
// files/paths to a werf command slice. Shared by Command and CommandWithoutRepo.
func appendValuesAndSecrets(cmd []string, werfConfig config.WerfConfig) []string {
	cmd = append(cmd, GetValuesFiles(werfConfig)...)
	cmd = append(cmd, GetValuesPaths(werfConfig)...)
	cmd = append(cmd, GetSecretValuesFiles(werfConfig)...)
	cmd = append(cmd, GetSecretValuesPaths(werfConfig)...)
	return cmd
}

// Command runs a werf command that requires a repo (--repo, --env, --dev, plus
// any configured extra values and secret values files/paths).
func Command(werfConfig config.WerfConfig, options *CommandOptions) {
	cmd := []string{
		"werf",
		options.Command,
		"--env",
		options.Env,
		"--repo",
		options.Repo,
		"--dev",
	}

	cmd = appendValuesAndSecrets(cmd, werfConfig)

	log.Info("Werf command", "cmd", cmd)
	execWerfCommand(cmd)
}

// CommandWithoutRepo runs a werf command without --repo (e.g. render or
// cleanup) but still applies --env, --dev, and configured extra values/secret
// values files and paths.
func CommandWithoutRepo(werfConfig config.WerfConfig, options *CommandNoRepoOptions) {
	cmd := noRepoArgs(werfConfig, options)

	log.Info("Werf command", "cmd", cmd)
	execWerfCommand(cmd)
}

// noRepoArgs returns the argument list of a werf command without --repo. A
// command in commandsWithoutValues gets no values and no secret values.
func noRepoArgs(werfConfig config.WerfConfig, options *CommandNoRepoOptions) []string {
	cmd := []string{
		"werf",
		options.Command,
		"--env",
		options.Env,
		"--dev",
	}
	if slices.Contains(commandsWithoutValues, options.Command) {
		return cmd
	}
	return appendValuesAndSecrets(cmd, werfConfig)
}
