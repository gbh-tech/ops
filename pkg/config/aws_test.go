package config

import (
	"strings"
	"testing"
)

func TestAWSConfigValidate(t *testing.T) {
	t.Parallel()
	accounts := map[string]string{"stage": "222222222222", "production": "444444444444"}
	tests := []struct {
		name    string
		cfg     AWSConfig
		wantErr string
	}{
		{name: "one account", cfg: AWSConfig{Region: "us-east-1", AccountId: "123456789012"}},
		{name: "one account per environment", cfg: AWSConfig{Region: "us-east-1", Accounts: accounts}},
		{
			name:    "both",
			cfg:     AWSConfig{Region: "us-east-1", AccountId: "123456789012", Accounts: accounts},
			wantErr: "set aws.account_id or aws.accounts, not both",
		},
		{
			name:    "neither",
			cfg:     AWSConfig{Region: "us-east-1"},
			wantErr: `aws.account_id "" does not seem to be a valid AWS account ID`,
		},
		{
			name:    "invalid account in the map",
			cfg:     AWSConfig{Region: "us-east-1", Accounts: map[string]string{"stage": "2222"}},
			wantErr: `aws.accounts.stage "2222" does not seem to be a valid AWS account ID`,
		},
		{
			name:    "invalid region",
			cfg:     AWSConfig{Region: "useast1", AccountId: "123456789012"},
			wantErr: `aws.region "useast1" does not seem valid`,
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
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestAWSConfigAccountFor(t *testing.T) {
	t.Parallel()
	multi := AWSConfig{Accounts: map[string]string{"stage": "222222222222", "production": "444444444444"}}
	tests := []struct {
		name    string
		cfg     AWSConfig
		env     string
		want    string
		wantErr string
	}{
		{name: "one account for all", cfg: AWSConfig{AccountId: "123456789012"}, env: "stage", want: "123456789012"},
		{name: "environment in the map", cfg: multi, env: "production", want: "444444444444"},
		{name: "environment in another case", cfg: multi, env: "Stage", want: "222222222222"},
		{
			name:    "environment not in the map",
			cfg:     multi,
			env:     "uat",
			wantErr: `aws.accounts has no account for environment "uat" (known: [production stage])`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.cfg.AccountFor(tt.env)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("AccountFor(%q) error = %v, want %q", tt.env, err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("AccountFor(%q) = %q, %v; want %q", tt.env, got, err, tt.want)
			}
		})
	}
}

func TestForEnv(t *testing.T) {
	t.Parallel()
	t.Run("one account for all returns the same config", func(t *testing.T) {
		t.Parallel()
		cfg := &OpsConfig{AWS: AWSConfig{Region: "us-east-1", AccountId: "123456789012"}}
		got, err := cfg.ForEnv("stage")
		if err != nil || got != cfg {
			t.Fatalf("ForEnv() = %p, %v; want the same config %p", got, err, cfg)
		}
	})
	t.Run("one account per environment scopes ARNs and the registry", func(t *testing.T) {
		t.Parallel()
		cfg := &OpsConfig{
			Provider: "aws",
			AWS:      AWSConfig{Region: "us-east-1", Accounts: map[string]string{"production": "444444444444"}},
			ECS:      ECSConfig{ExecutionRole: "{service}-{env}-execution"},
		}
		got, err := cfg.ForEnv("production")
		if err != nil {
			t.Fatalf("ForEnv() error = %v", err)
		}
		if got.AWS.AccountId != "444444444444" {
			t.Fatalf("AWS.AccountId = %q, want 444444444444", got.AWS.AccountId)
		}
		if want := "arn:aws:iam::444444444444:role/{service}-{env}-execution"; got.ECS.ResolvedExecutionRole(got.AWS) != want {
			t.Fatalf("ResolvedExecutionRole() = %q, want %q", got.ECS.ResolvedExecutionRole(got.AWS), want)
		}
		if want := "arn:aws:secretsmanager:us-east-1:444444444444:secret"; got.ECS.ResolvedSecretArnPrefix(got.AWS) != want {
			t.Fatalf("ResolvedSecretArnPrefix() = %q, want %q", got.ECS.ResolvedSecretArnPrefix(got.AWS), want)
		}
		if want := "444444444444.dkr.ecr.us-east-1.amazonaws.com"; got.RegistryURL() != want {
			t.Fatalf("RegistryURL() = %q, want %q", got.RegistryURL(), want)
		}
		if cfg.AWS.AccountId != "" {
			t.Fatalf("ForEnv changed the original config: AWS.AccountId = %q", cfg.AWS.AccountId)
		}
	})
	t.Run("environment not in the map", func(t *testing.T) {
		t.Parallel()
		cfg := &OpsConfig{Provider: "aws", AWS: AWSConfig{Accounts: map[string]string{"stage": "222222222222"}}}
		if _, err := cfg.ForEnv("production"); err == nil {
			t.Fatal("ForEnv() error = nil, want an error")
		}
	})
	t.Run("another cloud provider ignores aws.accounts", func(t *testing.T) {
		t.Parallel()
		cfg := &OpsConfig{Provider: "azure", AWS: AWSConfig{Accounts: map[string]string{"stage": "222222222222"}}}
		got, err := cfg.ForEnv("production")
		if err != nil || got != cfg {
			t.Fatalf("ForEnv() = %p, %v; want the same config %p", got, err, cfg)
		}
	})
}
