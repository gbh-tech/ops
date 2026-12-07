package github

import (
	"strings"
	"testing"
)

func TestTargetPrefersFlags(t *testing.T) {
	t.Setenv("GITHUB_OWNER", "")
	t.Setenv("GITHUB_REPO", "")

	owner, repo, err := Target("example-org", "example-repo")
	if err != nil || owner != "example-org" || repo != "example-repo" {
		t.Errorf("Target = %q, %q, %v; want the flag values and no error", owner, repo, err)
	}
}

func TestTargetFallsBackToEnvironment(t *testing.T) {
	t.Setenv("GITHUB_OWNER", "env-org")
	t.Setenv("GITHUB_REPO", "env-repo")

	owner, repo, err := Target("", "")
	if err != nil || owner != "env-org" || repo != "env-repo" {
		t.Errorf("Target = %q, %q, %v; want the environment values", owner, repo, err)
	}

	owner, repo, err = Target("flag-org", "")
	if err != nil || owner != "flag-org" || repo != "env-repo" {
		t.Errorf("Target = %q, %q, %v; want the flag owner and the environment repo", owner, repo, err)
	}
}

func TestTargetNamesTheMissingValue(t *testing.T) {
	t.Setenv("GITHUB_OWNER", "")
	t.Setenv("GITHUB_REPO", "")

	if _, _, err := Target("", "example-repo"); err == nil || !strings.Contains(err.Error(), "GITHUB_OWNER") {
		t.Errorf("error = %v, want one that names GITHUB_OWNER", err)
	}
	if _, _, err := Target("example-org", ""); err == nil || !strings.Contains(err.Error(), "GITHUB_REPO") {
		t.Errorf("error = %v, want one that names GITHUB_REPO", err)
	}
}
