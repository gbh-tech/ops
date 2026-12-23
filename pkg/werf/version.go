package werf

import (
	"fmt"
	"regexp"
	"strconv"

	"ops/pkg/config"
)

var versionRe = regexp.MustCompile(`(?m)^v?(\d+)\.\d+`)

func parseMajor(out string) (int, error) {
	m := versionRe.FindStringSubmatch(out)
	if m == nil {
		return 0, fmt.Errorf("cannot read the werf version from %q", out)
	}
	return strconv.Atoi(m[1])
}

func installedMajor() (int, error) {
	out, err := output("version")
	if err != nil {
		return 0, err
	}
	return parseMajor(string(out))
}

// checkVersion compares the installed werf with werf.version of the config.
func checkVersion(cfg config.WerfConfig, selectsServices bool) error {
	if cfg.Version == 0 && !selectsServices {
		return nil
	}
	major, err := installedMajor()
	if err != nil {
		return err
	}
	return versionError(cfg.Version, major, selectsServices)
}

func versionError(want, installed int, selectsServices bool) error {
	if want != 0 && installed != want {
		return fmt.Errorf("the repository needs werf v%d and the installed version is v%d", want, installed)
	}
	// werf v2 ignores the image names of converge and plan, and deploys everything.
	if selectsServices && installed < 3 {
		return fmt.Errorf("--service needs werf v3 and the installed version is v%d", installed)
	}
	return nil
}
