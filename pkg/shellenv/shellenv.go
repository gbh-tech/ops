// Package shellenv formats variables as POSIX shell "export" statements that a
// caller loads with eval.
package shellenv

import (
	"fmt"
	"sort"
	"strings"
)

// ValidName reports whether name is a POSIX shell variable name: a letter or
// an underscore, then letters, digits or underscores.
func ValidName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c == '_', c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9' && i > 0:
		default:
			return false
		}
	}
	return true
}

// Quote wraps value in single quotes. The shell expands nothing between single
// quotes, so "$", "`", "\" and newlines keep their literal value. A single
// quote in value closes the quotes, adds an escaped quote, and opens them
// again.
func Quote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// Exports returns one "export NAME='value'" line for each variable, sorted by
// name. It returns an error, and no output, when a name is not a shell
// variable name or a value has a NUL byte. The check runs on all variables
// first, so a caller never prints a partial result.
func Exports(vars map[string]string) (string, error) {
	names := Names(vars)
	for _, name := range names {
		if !ValidName(name) {
			return "", fmt.Errorf("%q is not a valid shell variable name", name)
		}
		if strings.ContainsRune(vars[name], 0) {
			return "", fmt.Errorf("the value of %s has a NUL byte, which an environment variable cannot hold", name)
		}
	}

	var b strings.Builder
	for _, name := range names {
		b.WriteString("export ")
		b.WriteString(name)
		b.WriteByte('=')
		b.WriteString(Quote(vars[name]))
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// Names returns the variable names in sorted order.
func Names(vars map[string]string) []string {
	names := make([]string, 0, len(vars))
	for name := range vars {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
