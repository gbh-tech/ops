package ecs

import (
	"strings"
	"testing"
)

func TestRunCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		flag        string
		args        []string
		dashAt      int
		interactive bool
		want        string
		wantErr     string
	}{
		{name: "flag only", flag: "ls /app", dashAt: -1, want: "ls /app"},
		{name: "after dash", args: []string{"ls", "-la", "/app"}, dashAt: 0, want: "ls -la /app"},
		{name: "white space goes in single quotes", args: []string{"sh", "-c", "echo hello"}, dashAt: 0, want: "sh -c 'echo hello'"},
		{name: "double quote goes in single quotes", args: []string{"echo", `"x"`}, dashAt: 0, want: `echo '"x"'`},
		{name: "empty argument", args: []string{"printf", ""}, dashAt: 0, want: "printf ''"},
		{name: "arguments before the dash are not the command", args: []string{"stray", "ls"}, dashAt: 1, want: "ls"},
		{name: "no dash ignores the arguments", args: []string{"ls"}, dashAt: -1, wantErr: "a command is required"},
		{name: "dash with no command", args: nil, dashAt: 0, wantErr: "a command is required"},
		{name: "flag and dash", flag: "ls", args: []string{"ls"}, dashAt: 0, wantErr: "not both"},
		{name: "single quote", args: []string{"echo", "it's"}, dashAt: 0, wantErr: "single quote"},
		{name: "shell takes no command", args: []string{"ls"}, dashAt: 0, interactive: true, wantErr: "takes no command"},
		{name: "shell ignores the flag", flag: "ls", dashAt: -1, interactive: true, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := runCommand(tt.flag, tt.args, tt.dashAt, tt.interactive)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one that has %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("command = %q, want %q", got, tt.want)
			}
		})
	}
}
