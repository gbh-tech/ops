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

func TestResolvedPersonalName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     SecretsConfig
		want    string
		wantErr string
	}{
		{name: "no personal secret", cfg: SecretsConfig{}},
		{
			name: "name with the user placeholder",
			cfg:  SecretsConfig{Personal: PersonalSecretConfig{Name: "personal/{user}"}},
			want: "personal/{user}",
		},
		{
			name: "name without a placeholder",
			cfg:  SecretsConfig{Provider: SecretsProviderAWS, Personal: PersonalSecretConfig{Name: "personal/shared"}},
			want: "personal/shared",
		},
		{
			name:    "unknown placeholder",
			cfg:     SecretsConfig{Personal: PersonalSecretConfig{Name: "personal/{email}"}},
			wantErr: "the placeholder {email}",
		},
		{
			name: "1password has no personal secret",
			cfg: SecretsConfig{
				Provider:    SecretsProviderOnePassword,
				OnePassword: OnePasswordConfig{Vault: "dev"},
				Personal:    PersonalSecretConfig{Name: "personal/{user}"},
			},
			wantErr: `works with the "aws" provider only`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.cfg.ResolvedPersonalName()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("ResolvedPersonalName() = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}
