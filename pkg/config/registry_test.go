package config

import "testing"

func TestRegistryTypeForCloud(t *testing.T) {
	t.Parallel()
	tests := []struct {
		cloud string
		want  string
	}{
		{"aws", "ecr"},
		{"azure", "acr"},
		{"gcp", "gar"},
		{"unknown", ""},
		{"", ""},
	}
	for _, tt := range tests {
		got := registryTypeForCloud(tt.cloud)
		if got != tt.want {
			t.Fatalf("registryTypeForCloud(%q) = %q, want %q", tt.cloud, got, tt.want)
		}
	}
}

func TestDeriveRegistryURL(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		cloud string
		cfg   OpsConfig
		want  string
	}{
		{
			name:  "aws with account and region",
			cloud: "aws",
			cfg:   OpsConfig{AWS: AWSConfig{AccountId: "123456789012", Region: "us-east-1"}},
			want:  "123456789012.dkr.ecr.us-east-1.amazonaws.com",
		},
		{
			name:  "aws missing region",
			cloud: "aws",
			cfg:   OpsConfig{AWS: AWSConfig{AccountId: "123456789012"}},
			want:  "",
		},
		{
			name:  "aws missing account",
			cloud: "aws",
			cfg:   OpsConfig{AWS: AWSConfig{Region: "us-east-1"}},
			want:  "",
		},
		{
			name:  "aws registry account wins over aws.account_id",
			cloud: "aws",
			cfg: OpsConfig{
				AWS:      AWSConfig{AccountId: "123456789012", Region: "us-east-1"},
				Registry: RegistryConfig{AccountId: "111111111111"},
			},
			want: "111111111111.dkr.ecr.us-east-1.amazonaws.com",
		},
		{
			name:  "aws registry account with aws.accounts",
			cloud: "aws",
			cfg: OpsConfig{
				AWS:      AWSConfig{Accounts: map[string]string{"stage": "222222222222"}, Region: "us-east-1"},
				Registry: RegistryConfig{AccountId: "111111111111"},
			},
			want: "111111111111.dkr.ecr.us-east-1.amazonaws.com",
		},
		{
			name:  "aws.accounts without an environment has no default registry",
			cloud: "aws",
			cfg:   OpsConfig{AWS: AWSConfig{Accounts: map[string]string{"stage": "222222222222"}, Region: "us-east-1"}},
			want:  "",
		},
		{
			name:  "azure returns empty",
			cloud: "azure",
			cfg:   OpsConfig{},
			want:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := deriveRegistryURL(tt.cloud, &tt.cfg)
			if got != tt.want {
				t.Fatalf("deriveRegistryURL(%q) = %q, want %q", tt.cloud, got, tt.want)
			}
		})
	}
}

func TestRegistryConfigValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		cfg     RegistryConfig
		wantErr string
	}{
		{name: "empty", cfg: RegistryConfig{}},
		{name: "account", cfg: RegistryConfig{AccountId: "111111111111"}},
		{name: "url", cfg: RegistryConfig{URL: "registry.example.com"}},
		{
			name:    "url and account",
			cfg:     RegistryConfig{URL: "registry.example.com", AccountId: "111111111111"},
			wantErr: "set registry.url or registry.account_id, not both",
		},
		{
			name:    "invalid account",
			cfg:     RegistryConfig{AccountId: "111"},
			wantErr: `registry.account_id "111" does not seem to be a valid AWS account ID`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.cfg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("Validate() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}
