package helm

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

// minDiffVersion is the first version of helm-diff that gives --kube-context
// to Helm 4.
var minDiffVersion = []int{3, 15, 1}

const diffInstallURL = "https://github.com/databus23/helm-diff#install"

var versionRe = regexp.MustCompile(`(?m)^v?(\d+)\.(\d+)\.(\d+)`)

func parseVersion(out string) ([]int, error) {
	m := versionRe.FindStringSubmatch(out)
	if m == nil {
		return nil, fmt.Errorf("cannot read a version from %q", out)
	}
	version := make([]int, 0, 3)
	for _, part := range m[1:] {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, err
		}
		version = append(version, n)
	}
	return version, nil
}

func installedMajor() (int, error) {
	out, err := output(context.Background(), "helm", "version", "--short")
	if err != nil {
		return 0, err
	}
	version, err := parseVersion(string(out))
	if err != nil {
		return 0, err
	}
	return version[0], nil
}

func checkDiffPlugin() error {
	out, err := output(context.Background(), "helm", "diff", "version")
	if err != nil {
		return fmt.Errorf("ops plan needs the plugin helm-diff (%s): %w", diffInstallURL, err)
	}
	return diffVersionError(string(out))
}

func diffVersionError(out string) error {
	version, err := parseVersion(out)
	if err != nil {
		return err
	}
	if slices.Compare(version, minDiffVersion) < 0 {
		return fmt.Errorf("ops plan needs helm-diff 3.15.1 or later, and the installed version is %d.%d.%d (%s)",
			version[0], version[1], version[2], diffInstallURL)
	}
	return nil
}
