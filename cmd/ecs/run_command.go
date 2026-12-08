package ecs

import (
	"errors"
	"fmt"
	"strings"
)

// runCommand returns the command for ECS Exec from the --command flag or
// from the arguments after "--". dashAt is the result of ArgsLenAtDash: the
// number of arguments before "--", or -1 when the command line has no "--".
//
// The two forms are equal:
//
//	ops run --app api --env stage --command "ls -la /app"
//	ops run --app api --env stage -- ls -la /app
func runCommand(flagCommand string, args []string, dashAt int, interactive bool) (string, error) {
	var after []string
	if dashAt >= 0 && dashAt <= len(args) {
		after = args[dashAt:]
	}

	if interactive {
		if len(after) > 0 {
			return "", errors.New("'shell' takes no command after --; use 'run' for a command, or --shell for the shell binary")
		}
		return "", nil
	}

	switch {
	case flagCommand != "" && len(after) > 0:
		return "", errors.New("give the command with --command or after --, not both")
	case flagCommand != "":
		return flagCommand, nil
	case len(after) > 0:
		return joinCommand(after)
	default:
		return "", errors.New("a command is required: add it after --, or use --command")
	}
}

// joinCommand makes one command string from separate arguments. ECS Exec
// takes the command as one string, so an argument that has white space goes
// in single quotes, the form that --command "sh -c 'echo hello'" uses. An
// argument that has a single quote cannot go in single quotes: the caller
// must write the full string with --command.
func joinCommand(args []string) (string, error) {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		switch {
		case strings.Contains(arg, "'"):
			return "", fmt.Errorf("the argument %q has a single quote; give the full command with --command", arg)
		case arg == "" || strings.ContainsAny(arg, " \t\n\""):
			parts = append(parts, "'"+arg+"'")
		default:
			parts = append(parts, arg)
		}
	}
	return strings.Join(parts, " "), nil
}
