package git

import (
	"context"
	gh "ops/pkg/github"

	"charm.land/log/v2"
	"github.com/google/go-github/v84/github"
	"github.com/spf13/cobra"
)

type tagCleanerCommandOptions struct {
	Owner    string
	Repo     string
	Quantity int
}

var TagCleanerCommand = &cobra.Command{
	Use:        "tag-cleaner",
	Short:      "Lists the most recent tags of a repository",
	Deprecated: "it lists tags and deletes nothing; it will be removed in the next major version",
	Run: func(cmd *cobra.Command, args []string) {
		opts := tagCleanerCommandFlags(cmd)

		// The flags come first: GITHUB_OWNER and GITHUB_REPO are needed
		// only for a value that no flag supplies.
		owner, repo, err := gh.Target(opts.Owner, opts.Repo)
		if err != nil {
			log.Fatal("The repository to list tags from is not known", "err", err)
		}

		tagOptions := &github.ListOptions{PerPage: opts.Quantity}

		tags, _, err := gh.Client().Repositories.ListTags(
			context.Background(),
			owner,
			repo,
			tagOptions,
		)
		if err != nil {
			log.Fatal("Failed to list tags", "owner", owner, "repo", repo, "err", err)
		}

		for _, tag := range tags {
			log.Info("Tag", "name", tag.GetName())
		}
	},
}

func tagCleanerCommandFlags(cmd *cobra.Command) tagCleanerCommandOptions {
	owner, _ := cmd.Flags().GetString("owner")
	repo, _ := cmd.Flags().GetString("repo")
	qty, _ := cmd.Flags().GetInt("quantity")

	return tagCleanerCommandOptions{
		Owner:    owner,
		Repo:     repo,
		Quantity: qty,
	}
}

func init() {
	TagCleanerCommand.Flags().StringP(
		"owner",
		"o",
		"",
		"Owner of the repository (defaults to the GITHUB_OWNER environment variable)",
	)
	TagCleanerCommand.Flags().StringP(
		"repo",
		"r",
		"",
		"Repository to list tags from (defaults to the GITHUB_REPO environment variable)",
	)
	TagCleanerCommand.Flags().IntP(
		"quantity",
		"n",
		100,
		"Number of tags to list",
	)
}
