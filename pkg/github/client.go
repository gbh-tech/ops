package github

import (
	"fmt"
	"os"

	"ops/pkg/utils"

	"github.com/google/go-github/v84/github"
)

// Client returns a GitHub client that authenticates with GITHUB_TOKEN. It
// needs no other variable: the caller supplies the owner and the repository.
func Client() *github.Client {
	token := utils.GetEnvironment("GITHUB_TOKEN")
	return github.NewClient(nil).WithAuthToken(token)
}

// Target returns the owner and the repository of a command. A value from a
// flag wins. GITHUB_OWNER and GITHUB_REPO supply a value that the flag does
// not, and only then must the variable be set.
func Target(owner, repo string) (string, string, error) {
	var err error
	if owner, err = valueOrEnv(owner, "--owner", "GITHUB_OWNER"); err != nil {
		return "", "", err
	}
	if repo, err = valueOrEnv(repo, "--repo", "GITHUB_REPO"); err != nil {
		return "", "", err
	}
	return owner, repo, nil
}

func valueOrEnv(value, flag, key string) (string, error) {
	if value != "" {
		return value, nil
	}
	if value = os.Getenv(key); value != "" {
		return value, nil
	}
	return "", fmt.Errorf("set %s or the %s environment variable", flag, key)
}
