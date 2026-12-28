package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var (
	// docCommandRe finds an ops command in inline code or in a command
	// substitution, for example `ops status` or "$(ops secrets export ...)".
	docCommandRe = regexp.MustCompile("(?:`|\\$\\()ops ([a-z][a-z0-9 -]*)")
	// docBlockCommandRe finds an ops command at the start of a line. The
	// test applies it only in a fenced code block: in the text, a sentence
	// can start with the word "ops".
	docBlockCommandRe = regexp.MustCompile(`^\s*(?:\$ )?ops ([a-z][a-z0-9 -]*)`)
)

// docCommand is an ops command that a Markdown text names, without the word
// "ops". inBlock is true for a command in a fenced code block, which a reader
// can copy and run.
type docCommand struct {
	text    string
	inBlock bool
}

// namesRemovedCommand reports whether a file names a removed command as
// history. Only the text and the tables of the upgrade guide can do that: a
// fenced code block, and each other file, must name a command that exists.
func namesRemovedCommand(file string, command docCommand) bool {
	name, _, _ := strings.Cut(command.text, " ")
	return filepath.Base(file) == "upgrading.md" && !command.inBlock &&
		slices.Contains(removedCommands, name)
}

// docCommands returns the ops commands that a Markdown text names.
func docCommands(text string) []docCommand {
	out := []docCommand{}
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inBlock = !inBlock
			continue
		}
		for _, match := range docCommandRe.FindAllStringSubmatch(line, -1) {
			out = append(out, docCommand{text: match[1], inBlock: inBlock})
		}
		if inBlock {
			if match := docBlockCommandRe.FindStringSubmatch(line); match != nil {
				out = append(out, docCommand{text: match[1], inBlock: true})
			}
		}
	}
	return out
}

// findSubcommand returns the subcommand of cmd that has the name or the alias
// token. It includes the deprecated commands, which the help does not list.
func findSubcommand(cmd *cobra.Command, token string) *cobra.Command {
	for _, sub := range cmd.Commands() {
		if sub.Name() == token || sub.HasAlias(token) {
			return sub
		}
	}
	return nil
}

// TestAgentDocsNameExistingCommands reads llms.txt and the files of docs/, and
// fails when one of them names an ops command that the command tree does not
// have. The agents of other repositories follow these files, so a command
// that changes must change here too.
//
// Not parallel: the test walks the command tree of the package, and Cobra
// sorts the children of a command on the first read.
func TestAgentDocsNameExistingCommands(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "docs", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, filepath.Join("..", "llms.txt"))
	if len(files) < 3 {
		t.Fatalf("found %d files, want llms.txt and the files of docs/", len(files))
	}

	checked := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range docCommands(string(data)) {
			if namesRemovedCommand(file, command) {
				continue
			}
			current := rootCmd
			for _, token := range strings.Fields(command.text) {
				if strings.HasPrefix(token, "-") || !current.HasSubCommands() {
					break
				}
				next := findSubcommand(current, token)
				if next == nil {
					t.Errorf("%s: `ops %s`: %q is not a command of %q", file, command.text, token, current.CommandPath())
					break
				}
				current = next
			}
			checked++
		}
	}
	if checked == 0 {
		t.Error("the files name no ops command; the pattern of this test is wrong")
	}
}

func TestDocCommands(t *testing.T) {
	t.Parallel()

	text := strings.Join([]string{
		"Run `ops status --app a` first. ops stops on an error.",
		"ops reads the config.",
		"```sh",
		"ops deploy --env stage",
		"  $ ops local run api -- sh",
		"x=\"$(ops secrets export -e local)\" && eval \"$x\"",
		"```",
		"ops render is not in a block here.",
	}, "\n")
	got := docCommands(text)
	want := []docCommand{
		{text: "status --app a"},
		{text: "deploy --env stage", inBlock: true},
		{text: "local run api -- sh", inBlock: true},
		{text: "secrets export -e local", inBlock: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("docCommands = %+v, want %+v", got, want)
	}
}

func TestNamesRemovedCommand(t *testing.T) {
	t.Parallel()

	upgrade := filepath.Join("..", "docs", "upgrading.md")
	tests := []struct {
		name    string
		file    string
		command docCommand
		want    bool
	}{
		{name: "text of the upgrade guide", file: upgrade, command: docCommand{text: "ecs render"}, want: true},
		{name: "code block of the upgrade guide", file: upgrade, command: docCommand{text: "ecs render", inBlock: true}},
		{name: "text of another file", file: filepath.Join("..", "docs", "agent-guide.md"), command: docCommand{text: "ecs render"}},
		{name: "command that is not in the list", file: upgrade, command: docCommand{text: "rendr"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := namesRemovedCommand(tt.file, tt.command); got != tt.want {
				t.Errorf("namesRemovedCommand(%q, %+v) = %t, want %t", tt.file, tt.command, got, tt.want)
			}
		})
	}
}
