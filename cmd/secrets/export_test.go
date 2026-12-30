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

	// --root is a flag of "encrypt" and "decrypt". Version 1.27.0 removed it from
	// the group, so the form with the flag before the subcommand fails.
	tests := []struct {
		argv    []string
		wantErr bool
	}{
		{argv: []string{"encrypt", "--root"}},
		{argv: []string{"decrypt", "-r"}},
		{argv: []string{"-e", "stage", "encrypt"}},
		{argv: []string{"encrypt", "-e", "stage"}},
		{argv: []string{"--root", "encrypt"}, wantErr: true},
		{argv: []string{"list", "--root"}, wantErr: true},
		{argv: []string{"encrypt", "--custom"}, wantErr: true},
	}
	for _, tt := range tests {
		c, rest, err := Command.Find(tt.argv)
		if err == nil {
			err = c.ParseFlags(rest)
		}
		if (err != nil) != tt.wantErr {
			t.Errorf("ops secrets %v: error = %v, want an error: %v", tt.argv, err, tt.wantErr)
		}
	}
}
