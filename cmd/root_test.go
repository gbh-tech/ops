package cmd

import (
	"fmt"
	"os"
	"slices"
	"sort"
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

func localFlagNames(cmd *cobra.Command) []string {
	names := []string{}
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		names = append(names, f.Name+"/"+f.Shorthand)
	})
	cmd.InheritedFlags().VisitAll(func(f *pflag.Flag) {
		names = append(names, f.Name+"/"+f.Shorthand)
	})
	sort.Strings(names)
	return names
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

// Each "ops ecs" subcommand that moved has a top-level twin with the same
// aliases and the same flags, and the "ops ecs" form is deprecated.
func TestMovedEcsCommandsHaveTopLevelTwin(t *testing.T) {
	ecs := findChild(rootCmd, "ecs")
	if ecs == nil {
		t.Fatal("ecs command not found")
	}
	// "ops ecs secrets" has a new name in the "ops secrets" group.
	renamed := map[string][]string{"secrets": {"secrets", "list"}}

	for _, sub := range ecs.Commands() {
		name := sub.Name()
		if path, ok := renamed[name]; ok {
			target, _, err := rootCmd.Find(path)
			if err != nil || target.Name() != path[len(path)-1] {
				t.Errorf("ops ecs %s has no twin at ops %s", name, strings.Join(path, " "))
				continue
			}
			if sub.Deprecated == "" {
				t.Errorf("ops ecs %s is not deprecated", name)
			}
			if target.Deprecated != "" {
				t.Errorf("ops %s must not be deprecated", strings.Join(path, " "))
			}
			continue
		}
		top := findChild(rootCmd, name)
		if top == nil {
			t.Errorf("ops ecs %s has no top-level twin", name)
			continue
		}
		if sub.Deprecated == "" {
			t.Errorf("ops ecs %s is not deprecated", name)
		}
		if top.Deprecated != "" {
			t.Errorf("ops %s must not be deprecated", name)
		}
		if got, want := strings.Join(top.Aliases, ","), strings.Join(sub.Aliases, ","); got != want {
			t.Errorf("ops %s aliases = %q, want %q", name, got, want)
		}
		got, want := localFlagNames(top), localFlagNames(sub)
		if name == "deploy" {
			// "ops deploy" has the flags of the ECS deploy and the flags of
			// the werf backend.
			for _, f := range want {
				if !slices.Contains(got, f) {
					t.Errorf("ops deploy lacks the flag %s of ops ecs deploy", f)
				}
			}
		} else if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("ops %s flags = %v, want %v", name, got, want)
		}
		if strings.Contains(top.Long+top.Example, "ops ecs ") {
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
