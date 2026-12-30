package secrets

import (
	"testing"
)

func TestSecretsGroupLayout(t *testing.T) {
	t.Parallel()

	if !Command.HasAlias("secret") {
		t.Error("ops secrets has no \"secret\" alias")
	}

	subcommands := map[string]bool{}
	for _, sub := range Command.Commands() {
		subcommands[sub.Name()] = true
	}
	for _, name := range []string{"list", "export", "encrypt", "decrypt"} {
		if !subcommands[name] {
			t.Errorf("ops secrets %s is not registered", name)
		}
	}

	// Existing calls put --root before the subcommand, so the flag stays a
	// persistent flag of the group until a major release.
	for _, argv := range [][]string{
		{"--root", "encrypt"},
		{"-r", "decrypt"},
		{"-e", "stage", "--root", "encrypt"},
		{"encrypt", "--root"},
	} {
		c, rest, err := Command.Find(argv)
		if err != nil {
			t.Errorf("ops secrets %v: %v", argv, err)
			continue
		}
		if err := c.ParseFlags(rest); err != nil {
			t.Errorf("ops secrets %v: %v", argv, err)
		}
	}
}
