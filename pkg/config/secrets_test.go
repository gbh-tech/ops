package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecretsResolvedProvider(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		cfg     SecretsConfig
		want    string
		wantErr string
	}{
		{name: "default", cfg: SecretsConfig{}, want: "aws"},
		{name: "aws", cfg: SecretsConfig{Provider: "aws"}, want: "aws"},
		{
			name: "1password",
			cfg:  SecretsConfig{Provider: "1password", OnePassword: OnePasswordConfig{Vault: "example"}},
			want: "1password",
		},
		{name: "1password without vault", cfg: SecretsConfig{Provider: "1password"}, wantErr: "secrets.onepassword.vault"},
		{name: "unknown", cfg: SecretsConfig{Provider: "vault"}, wantErr: "not supported"},
	}
	for _, tc := range cases {
		got, err := tc.cfg.ResolvedProvider()
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%s: error = %v, want one that contains %q", tc.name, err, tc.wantErr)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("%s: ResolvedProvider = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}

// TestSecretsConfigFromFile reads the section from a real YAML file, so the
// key names in the docs match the struct tags.
func TestSecretsConfigFromFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "secrets:\n  provider: 1password\n  onepassword:\n    vault: Example Vault\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Read(path)
	if err != nil {
		t.Fatalf("Read returned an error: %v", err)
	}
	if cfg.Secrets.Provider != "1password" || cfg.Secrets.OnePassword.Vault != "Example Vault" {
		t.Errorf("secrets section = %+v", cfg.Secrets)
	}
}
