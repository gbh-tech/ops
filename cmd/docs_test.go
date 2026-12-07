package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// docCommandRe finds an ops command in inline code, for example `ops status`
// or `ops secrets export --app <app>`.
var docCommandRe = regexp.MustCompile("`ops ([a-z][a-z0-9 -]*)")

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
func TestAgentDocsNameExistingCommands(t *testing.T) {
	t.Parallel()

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
		for _, match := range docCommandRe.FindAllStringSubmatch(string(data), -1) {
			current := rootCmd
			for _, token := range strings.Fields(match[1]) {
				if strings.HasPrefix(token, "-") || !current.HasSubCommands() {
					break
				}
				next := findSubcommand(current, token)
				if next == nil {
					t.Errorf("%s: `ops %s`: %q is not a command of %q", file, match[1], token, current.CommandPath())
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
