package ecs

import (
	"testing"

	"ops/pkg/config"
)

// With aws.accounts, the config that ForEnv returns gives each environment
// the ARNs of its own account, and the registry stays in registry.account_id.
func TestBaseConfigForWithAccounts(t *testing.T) {
	t.Parallel()
	cfg := &config.OpsConfig{
		Provider: "aws",
		AWS: config.AWSConfig{
			Region:   "us-east-1",
			Accounts: map[string]string{"stage": "222222222222", "production": "444444444444"},
		},
		Registry: config.RegistryConfig{AccountId: "111111111111", Repository: "{service}"},
		ECS: config.ECSConfig{
			Cluster:       "billing-{env}",
			ExecutionRole: "{service}-{env}-execution",
			TaskRole:      "{service}-{env}-task",
		},
	}
	tests := []struct {
		env           string
		account       string
		executionRole string
		secretPrefix  string
	}{
		{"stage", "222222222222", "arn:aws:iam::222222222222:role/{service}-{env}-execution", "arn:aws:secretsmanager:us-east-1:222222222222:secret"},
		{"production", "444444444444", "arn:aws:iam::444444444444:role/{service}-{env}-execution", "arn:aws:secretsmanager:us-east-1:444444444444:secret"},
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			t.Parallel()
			scoped, err := cfg.ForEnv(tt.env)
			if err != nil {
				t.Fatalf("ForEnv(%q) error = %v", tt.env, err)
			}
			base := BaseConfigFor(scoped, tt.env)
			if base.AWS.AccountID != tt.account {
				t.Errorf("AccountID = %q, want %q", base.AWS.AccountID, tt.account)
			}
			if base.ECS.ExecutionRole != tt.executionRole {
				t.Errorf("ExecutionRole = %q, want %q", base.ECS.ExecutionRole, tt.executionRole)
			}
			if base.ECS.SecretArnPrefix != tt.secretPrefix {
				t.Errorf("SecretArnPrefix = %q, want %q", base.ECS.SecretArnPrefix, tt.secretPrefix)
			}
			if want := "111111111111.dkr.ecr.us-east-1.amazonaws.com"; base.AWS.ECRUrl != want {
				t.Errorf("ECRUrl = %q, want %q", base.AWS.ECRUrl, want)
			}
			if want := "billing-" + tt.env; base.ECS.Cluster != want {
				t.Errorf("Cluster = %q, want %q", base.ECS.Cluster, want)
			}
		})
	}
}
