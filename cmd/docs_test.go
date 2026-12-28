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

// docCommands returns the ops commands that a Markdown text names, without
// the word "ops".
func docCommands(text string) []string {
	out := []string{}
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inBlock = !inBlock
			continue
		}
		for _, match := range docCommandRe.FindAllStringSubmatch(line, -1) {
			out = append(out, match[1])
		}
		if inBlock {
			if match := docBlockCommandRe.FindStringSubmatch(line); match != nil {
				out = append(out, match[1])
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
			current := rootCmd
			tokens := strings.Fields(command)
			if len(tokens) > 0 && slices.Contains(removedCommands, tokens[0]) {
				// The upgrade guide names a removed command and its replacement.
				continue
			}
			for _, token := range tokens {
				if strings.HasPrefix(token, "-") || !current.HasSubCommands() {
					break
				}
				next := findSubcommand(current, token)
				if next == nil {
					t.Errorf("%s: `ops %s`: %q is not a command of %q", file, command, token, current.CommandPath())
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
	want := []string{"status --app a", "deploy --env stage", "local run api -- sh", "secrets export -e local"}
	if !slices.Equal(got, want) {
		t.Errorf("docCommands = %q, want %q", got, want)
	}
}
