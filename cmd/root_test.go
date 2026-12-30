package cmd

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func walkCommands(cmd *cobra.Command, fn func(*cobra.Command)) {
	fn(cmd)
	for _, sub := range cmd.Commands() {
		walkCommands(sub, fn)
	}
}

func ancestorPersistentShorthands(cmd *cobra.Command) map[string]string {
	out := make(map[string]string)
	for parent := cmd.Parent(); parent != nil; parent = parent.Parent() {
		parent.PersistentFlags().VisitAll(func(f *pflag.Flag) {
			if f.Shorthand != "" {
				out[f.Shorthand] = f.Name
			}
		})
	}
	return out
}

func TestNoShorthandFlagConflicts(t *testing.T) {
	t.Parallel()

	conflicts := []string{}

	walkCommands(rootCmd, func(cmd *cobra.Command) {
		inherited := ancestorPersistentShorthands(cmd)
		if len(inherited) == 0 {
			return
		}

		check := func(fs *pflag.FlagSet) {
			fs.VisitAll(func(f *pflag.Flag) {
				if f.Shorthand == "" {
					return
				}
				if parentFlagName, ok := inherited[f.Shorthand]; ok {
					conflicts = append(conflicts, fmt.Sprintf(
						"  %s: local -%s (--%s) conflicts with ancestor persistent --%s",
						cmd.CommandPath(), f.Shorthand, f.Name, parentFlagName,
					))
				}
			})
		}

		check(cmd.LocalNonPersistentFlags())
		check(cmd.PersistentFlags())

		ownPersistent := make(map[string]string)
		cmd.PersistentFlags().VisitAll(func(f *pflag.Flag) {
			if f.Shorthand != "" {
				ownPersistent[f.Shorthand] = f.Name
			}
		})
		cmd.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
			if f.Shorthand == "" {
				return
			}
			if persistentFlagName, ok := ownPersistent[f.Shorthand]; ok {
				conflicts = append(conflicts, fmt.Sprintf(
					"  %s: local -%s (--%s) conflicts with own persistent --%s",
					cmd.CommandPath(), f.Shorthand, f.Name, persistentFlagName,
				))
			}
		})
	})

	if len(conflicts) > 0 {
		t.Errorf("shorthand flag conflicts detected (would panic at runtime):\n%s",
			strings.Join(conflicts, "\n"))
	}
}

func findChild(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}

// Every command must merge its own flags with the inherited ones without a
// panic. Cobra panics at the first --help or execution otherwise.
func TestFlagSetsMerge(t *testing.T) {
	walkCommands(rootCmd, func(cmd *cobra.Command) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s: flag merge panics: %v", cmd.CommandPath(), r)
			}
		}()
		cmd.LocalFlags()
		cmd.InheritedFlags()
	})
}

func TestCommandGroupsAreRegistered(t *testing.T) {
	for name, id := range commandGroups {
		if !rootCmd.ContainsGroup(id) {
			t.Errorf("command %q uses group %q, which is not registered", name, id)
		}
		c := findChild(rootCmd, name)
		if c == nil {
			t.Errorf("commandGroups names %q, which is not a root command", name)
			continue
		}
		if c.GroupID != id {
			t.Errorf("command %q has group %q, want %q", name, c.GroupID, id)
		}
	}
}

// removedCommands lists the commands that version 1.27.0 removed. The upgrade
// guide names them for a reader who upgrades, so the docs test accepts them.
var removedCommands = []string{"ecs", "env", "tag-cleaner"}

func TestRemovedCommandsAreAbsent(t *testing.T) {
	for _, name := range removedCommands {
		if findChild(rootCmd, name) != nil {
			t.Errorf("ops %s is in the command tree; version 1.27.0 removed it", name)
		}
	}

	secrets := findChild(rootCmd, "secrets")
	if secrets == nil {
		t.Fatal("ops secrets not found")
	}
	for _, flag := range []string{"custom", "root"} {
		if secrets.PersistentFlags().Lookup(flag) != nil {
			t.Errorf("ops secrets has the persistent flag --%s; version 1.27.0 removed it from the group", flag)
		}
	}
	for _, name := range []string{"encrypt", "decrypt"} {
		c := findChild(secrets, name)
		if c == nil {
			t.Fatalf("ops secrets %s not found", name)
		}
		if c.Flags().Lookup("root") == nil {
			t.Errorf("ops secrets %s does not declare --root", name)
		}
	}
}

// Each ECS command is at the top level, takes --app and --env, and its help
// does not name the removed "ops ecs" group.
func TestEcsCommandsAreAtTopLevel(t *testing.T) {
	names := []string{
		"render", "status", "wait", "rollback", "db-migrate", "schedule-run",
		"run", "cleanup", "logs", "vars", "port-forward", "db-proxy",
	}
	for _, name := range names {
		c := findChild(rootCmd, name)
		if c == nil {
			t.Errorf("ops %s not found", name)
			continue
		}
		for _, flag := range []string{"app", "env"} {
			if c.Flags().Lookup(flag) == nil {
				t.Errorf("ops %s does not declare --%s", name, flag)
			}
		}
		if strings.Contains(c.Long+c.Example, "ops ecs ") {
			t.Errorf("ops %s help still names \"ops ecs\"", name)
		}
	}
}

// Cobra prints a deprecation notice with Command.Printf, which writes to
// OutOrStderr. Callers parse stdout (for example "vars -f dotenv -o -"), so
// the root command must not redirect that writer.
func TestDeprecationNoticeGoesToStderr(t *testing.T) {
	if rootCmd.OutOrStderr() != os.Stderr {
		t.Error("the root command redirects OutOrStderr; deprecation notices would not go to stderr")
	}
}

// The werf backend rejects --app-config on "ops deploy" and "ops render".
// The check finds a flag by its name, so the two commands must inherit the
// flag from the root command.
func TestBackendCommandsInheritAppConfig(t *testing.T) {
	for _, name := range []string{"deploy", "render"} {
		c := findChild(rootCmd, name)
		if c == nil {
			t.Fatalf("ops %s not found", name)
		}
		if c.InheritedFlags().Lookup("app-config") == nil {
			t.Errorf("ops %s does not inherit --app-config", name)
		}
	}
}
