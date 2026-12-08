package aws

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type fakeCallerIdentity struct {
	account string
	err     error
}

func (f fakeCallerIdentity) GetCallerIdentity(context.Context, *sts.GetCallerIdentityInput, ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &sts.GetCallerIdentityOutput{Account: aws.String(f.account)}, nil
}

func TestCheckAccount(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		client  fakeCallerIdentity
		wantErr string
	}{
		{name: "same account", client: fakeCallerIdentity{account: "222222222222"}},
		{
			name:    "another account",
			client:  fakeCallerIdentity{account: "333333333333"},
			wantErr: `belong to account 333333333333, but environment "stage" deploys to account 222222222222`,
		},
		{
			name:    "credentials cannot be read",
			client:  fakeCallerIdentity{err: errors.New("no credentials")},
			wantErr: "reading the account of the AWS credentials: no credentials",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := CheckAccount(context.Background(), tt.client, "222222222222", "stage")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("CheckAccount() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("CheckAccount() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
