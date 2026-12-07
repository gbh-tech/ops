package shellenv

import (
	"os/exec"
	"strings"
	"testing"
)

func TestValidName(t *testing.T) {
	t.Parallel()

	valid := []string{"A", "_", "_A1", "DATABASE_URL", "lower_case", "A1"}
	for _, name := range valid {
		if !ValidName(name) {
			t.Errorf("ValidName(%q) = false, want true", name)
		}
	}

	invalid := []string{"", "1A", "A-B", "A.B", "A B", "A=B", "A;rm", "A$(id)", "ÑAME", "A\n"}
	for _, name := range invalid {
		if ValidName(name) {
			t.Errorf("ValidName(%q) = true, want false", name)
		}
	}
}

func TestQuote(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"":            `''`,
		"plain":       `'plain'`,
		"with space":  `'with space'`,
		"it's":        `'it'\''s'`,
		"'":           `''\'''`,
		"$HOME":       `'$HOME'`,
		"`id`":        "'`id`'",
		`back\slash`:  `'back\slash'`,
		"line1\nline": "'line1\nline'",
	}
	for in, want := range cases {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestExportsSortsAndQuotes(t *testing.T) {
	t.Parallel()

	got, err := Exports(map[string]string{"B": "two", "A": "o'ne"})
	if err != nil {
		t.Fatalf("Exports returned an error: %v", err)
	}
	want := "export A='o'\\''ne'\nexport B='two'\n"
	if got != want {
		t.Errorf("Exports = %q, want %q", got, want)
	}
}

func TestExportsRejectsBadInput(t *testing.T) {
	t.Parallel()

	cases := map[string]map[string]string{
		"invalid name": {"GOOD": "x", "BAD-NAME": "y"},
		"injection":    {"A; touch /tmp/x #": "y"},
		"NUL byte":     {"A": "x\x00y"},
	}
	for label, vars := range cases {
		got, err := Exports(vars)
		if err == nil {
			t.Errorf("%s: Exports returned no error", label)
		}
		if got != "" {
			t.Errorf("%s: Exports returned output %q with an error", label, got)
		}
	}
}

func TestExportsEmpty(t *testing.T) {
	t.Parallel()

	got, err := Exports(nil)
	if err != nil || got != "" {
		t.Errorf("Exports(nil) = %q, %v; want empty output and no error", got, err)
	}
}

// TestExportsRoundTripInShell loads the output with eval in a real shell and
// reads each value back. It proves that the shell expands nothing in a value.
func TestExportsRoundTripInShell(t *testing.T) {
	t.Parallel()

	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}

	vars := map[string]string{
		"PLAIN":     "value",
		"EMPTY":     "",
		"QUOTE":     "it's a 'test'",
		"DOUBLE":    `say "hi"`,
		"DOLLAR":    "$HOME ${PATH} $(id)",
		"BACKTICK":  "`id`",
		"BACKSLASH": `a\b\\c\n`,
		"NEWLINE":   "line1\nline2\n\nline4",
		"SPACES":    "  two  spaces  ",
		"SEMICOLON": "a; echo injected",
		"GLOB":      "* ? [a-z]",
		"UNICODE":   "contraseña ✓",
	}
	script, err := Exports(vars)
	if err != nil {
		t.Fatalf("Exports returned an error: %v", err)
	}

	for name, want := range vars {
		// The "x" suffix keeps the trailing newlines that command
		// substitution removes.
		cmd := exec.Command(sh, "-c", `eval "$1"; printenv "$2"; printf x`, "sh", script, name)
		out, err := cmd.Output()
		if err != nil {
			t.Errorf("%s: the shell failed: %v", name, err)
			continue
		}
		got := strings.TrimSuffix(strings.TrimSuffix(string(out), "x"), "\n")
		if got != want {
			t.Errorf("%s: the shell read %q, want %q", name, got, want)
		}
	}
}
